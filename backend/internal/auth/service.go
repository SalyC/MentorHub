package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

var (
	ErrEmailTaken           = errors.New("email already taken")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrInvalidToken         = errors.New("invalid token")
	ErrUserBlocked          = errors.New("user is blocked")
	ErrInvalidRole          = errors.New("invalid user role")
	ErrUserNotFound         = errors.New("user not found")
	ErrCannotModifySelf     = errors.New("administrators cannot modify their own access")
	ErrInvalidProfile       = errors.New("invalid profile data")
	ErrNotificationNotFound = errors.New("notification not found")
)

type UserRegisteredEvent struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	ListUsers(ctx context.Context) ([]AdminUser, error)
	GetAdminStats(ctx context.Context) (AdminStats, error)
	UpdateRole(ctx context.Context, id uuid.UUID, role Role) error
	SetBlocked(ctx context.Context, id uuid.UUID, blocked bool) error
	SetTelegramLinkCode(ctx context.Context, userID uuid.UUID, code string) error
	UpdateProfile(ctx context.Context, id uuid.UUID, firstName, lastName, avatarURL string) error
	GetProfileStats(ctx context.Context, id uuid.UUID) (ProfileStats, error)
	GetNotifications(ctx context.Context, userID uuid.UUID) ([]Notification, error)
	MarkNotificationRead(ctx context.Context, userID, notificationID uuid.UUID) error
}

type EventProducer interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
}

type TokenManagerInterface interface {
	GenerateTokenPair(userID uuid.UUID, role Role) (string, string, error)
	ValidateToken(token string) (*Claims, error)
}
type TokenStoreInterface interface {
	Save(ctx context.Context, userID uuid.UUID, tokenID string, ttl time.Duration) error
	Delete(ctx context.Context, userID uuid.UUID, tokenID string) error
	Exists(ctx context.Context, userID uuid.UUID, tokenID string) (bool, error)
}

type Service struct {
	userRepo     UserRepository
	tokenManager TokenManagerInterface
	tokenStore   TokenStoreInterface
	producer     EventProducer
	refreshTTL   time.Duration
}

func NewService(
	userRepo UserRepository,
	tokenManager TokenManagerInterface,
	tokenStore TokenStoreInterface,
	producer EventProducer,
	refreshTTL time.Duration,
) *Service {
	return &Service{
		userRepo:     userRepo,
		tokenManager: tokenManager,
		tokenStore:   tokenStore,
		producer:     producer,
		refreshTTL:   refreshTTL,
	}
}

func (s *Service) Register(ctx context.Context, email, password string) (*User, error) {
	now := time.Now()
	_, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil {
		return nil, ErrEmailTaken
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("check email: %w", err)
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hash,
		Role:         RoleStudent,
		IsBlocked:    false,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err = s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	event := UserRegisteredEvent{
		UserID: user.ID.String(),
		Email:  email,
		Role:   string(user.Role),
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("marshal event: %w", err)
	}

	if err = s.producer.WriteMessages(ctx, kafka.Message{
		Topic: "user.registered",
		Value: payload,
	}); err != nil {
		return nil, fmt.Errorf("publish user.registered: %w", err) // TODO: вообще кафка не должна в проде ронять регу
	}
	return user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (*User, string, string, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", "", fmt.Errorf("get user by email: %w", err)
	}

	err = CheckPassword(password, user.PasswordHash)
	if err != nil {
		return nil, "", "", ErrInvalidCredentials
	}
	if user.IsBlocked {
		return nil, "", "", ErrUserBlocked
	}

	accessToken, refreshToken, err := s.tokenManager.GenerateTokenPair(user.ID, user.Role)
	if err != nil {
		return nil, "", "", fmt.Errorf("generate token: %w", err)
	}

	claims, err := s.tokenManager.ValidateToken(refreshToken)
	if err != nil {
		return nil, "", "", fmt.Errorf("validate refresh: %w", err)
	}

	err = s.tokenStore.Save(ctx, user.ID, claims.ID, s.refreshTTL)
	if err != nil {
		return nil, "", "", fmt.Errorf("save refresh token: %w", err)
	}
	return user, accessToken, refreshToken, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (string, string, error) {
	claims, err := s.tokenManager.ValidateToken(refreshToken)
	if err != nil {
		return "", "", ErrInvalidToken
	}
	if claims.ID == "" {
		return "", "", ErrInvalidToken
	}

	exists, err := s.tokenStore.Exists(ctx, claims.UserID, claims.ID)
	if err != nil {
		return "", "", fmt.Errorf("check refresh token: %w", err)
	}
	if !exists {
		return "", "", ErrInvalidToken
	}

	if err = s.tokenStore.Delete(ctx, claims.UserID, claims.ID); err != nil {
		return "", "", fmt.Errorf("delete old refresh token: %w", err)
	}

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", ErrInvalidToken
	}
	if err != nil {
		return "", "", fmt.Errorf("get user: %w", err)
	}
	if user.IsBlocked {
		return "", "", ErrUserBlocked
	}
	accessToken, refreshToken, err := s.tokenManager.GenerateTokenPair(user.ID, user.Role)
	if err != nil {
		return "", "", fmt.Errorf("generate tokens: %w", err)
	}
	newClaims, err := s.tokenManager.ValidateToken(refreshToken)
	if err != nil {
		return "", "", fmt.Errorf("validate new refresh: %w", err)
	}

	if err := s.tokenStore.Save(ctx, user.ID, newClaims.ID, s.refreshTTL); err != nil {
		return "", "", fmt.Errorf("save refresh token: %w", err)
	}

	return accessToken, refreshToken, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	claims, err := s.tokenManager.ValidateToken(refreshToken)
	if err != nil {
		return nil
	}

	if err := s.tokenStore.Delete(ctx, claims.UserID, claims.ID); err != nil {
		return fmt.Errorf("delete refresh token: %w", err)
	}

	return nil
}

func (s *Service) GenerateTelegramLinkCode(ctx context.Context, userID uuid.UUID) (string, error) {
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate telegram link code: %w", err)
	}
	code := hex.EncodeToString(randomBytes)
	err := s.userRepo.SetTelegramLinkCode(ctx, userID, code)
	if err != nil {
		return "", fmt.Errorf("save telegram link code: %w", err)
	}

	return code, nil
}

func (s *Service) GetUser(ctx context.Context, userID uuid.UUID) (*User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, avatarURL string) (*User, error) {
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)
	avatarURL = strings.TrimSpace(avatarURL)
	if len(firstName) > 100 || len(lastName) > 100 || len(avatarURL) > 400000 {
		return nil, ErrInvalidProfile
	}
	if err := s.userRepo.UpdateProfile(ctx, userID, firstName, lastName, avatarURL); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("update profile: %w", err)
	}
	return s.GetUser(ctx, userID)
}

func (s *Service) GetProfileStats(ctx context.Context, userID uuid.UUID) (ProfileStats, error) {
	stats, err := s.userRepo.GetProfileStats(ctx, userID)
	if err != nil {
		return ProfileStats{}, fmt.Errorf("get profile stats: %w", err)
	}
	return stats, nil
}

func (s *Service) GetNotifications(ctx context.Context, userID uuid.UUID) ([]Notification, error) {
	notifications, err := s.userRepo.GetNotifications(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get notifications: %w", err)
	}
	return notifications, nil
}

func (s *Service) MarkNotificationRead(ctx context.Context, userID, notificationID uuid.UUID) error {
	if err := s.userRepo.MarkNotificationRead(ctx, userID, notificationID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotificationNotFound
		}
		return fmt.Errorf("mark notification read: %w", err)
	}
	return nil
}

func (s *Service) ListUsers(ctx context.Context) ([]AdminUser, error) {
	users, err := s.userRepo.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}

func (s *Service) GetAdminStats(ctx context.Context) (AdminStats, error) {
	stats, err := s.userRepo.GetAdminStats(ctx)
	if err != nil {
		return AdminStats{}, fmt.Errorf("get admin stats: %w", err)
	}
	return stats, nil
}

func (s *Service) UpdateUserRole(ctx context.Context, actorID, userID uuid.UUID, role Role) error {
	if role != RoleStudent && role != RoleMentor && role != RoleAdmin {
		return ErrInvalidRole
	}
	if actorID == userID {
		return ErrCannotModifySelf
	}
	if err := s.userRepo.UpdateRole(ctx, userID, role); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		}
		return fmt.Errorf("update user role: %w", err)
	}
	return nil
}

func (s *Service) SetUserBlocked(ctx context.Context, actorID, userID uuid.UUID, blocked bool) error {
	if actorID == userID && blocked {
		return ErrCannotModifySelf
	}
	if err := s.userRepo.SetBlocked(ctx, userID, blocked); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		}
		return fmt.Errorf("update user blocked state: %w", err)
	}
	return nil
}
