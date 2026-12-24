package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

const (
	telegramAPIDefaultURL = "https://api.telegram.org"
	pollTimeout           = 30
	pollRetryDelay        = 2 * time.Second
)

type TelegramResponse struct {
	Ok          bool             `json:"ok"`
	Description string           `json:"description,omitempty"`
	Result      []TelegramUpdate `json:"result"`
}

type TelegramUpdate struct {
	UpdateID int `json:"update_id"`
	Message  struct {
		Text string `json:"text"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
}

type Bot struct {
	token      string
	db         *sqlx.DB
	httpClient *http.Client
	apiBaseURL string
}

func NewBot(token string, db *sqlx.DB) *Bot {
	return &Bot{
		token:      token,
		db:         db,
		httpClient: &http.Client{Timeout: 40 * time.Second},
		apiBaseURL: telegramAPIDefaultURL,
	}
}

func (b *Bot) Start(ctx context.Context) error {
	if b.token == "" {
		return errors.New("Telegram bot token is empty")
	}
	if b.db == nil {
		return errors.New("Telegram bot database is nil")
	}

	lastUpdateID := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil
		}

		updates, err := b.getUpdates(ctx, lastUpdateID)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			log.Printf("Telegram polling failed: %v", err)
			if !waitForRetry(ctx) {
				return nil
			}
			continue
		}

		retryUpdates := false
		for _, update := range updates {
			if err := b.handleUpdate(ctx, update); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				log.Printf("Telegram update %d failed: %v", update.UpdateID, err)
				retryUpdates = true
				break
			}
			if update.UpdateID > lastUpdateID {
				lastUpdateID = update.UpdateID
			}
		}
		if retryUpdates && !waitForRetry(ctx) {
			return nil
		}
	}
}

func (b *Bot) getUpdates(ctx context.Context, lastUpdateID int) ([]TelegramUpdate, error) {
	endpoint := fmt.Sprintf("%s/bot%s/getUpdates?timeout=%d", strings.TrimRight(b.apiBaseURL, "/"), b.token, pollTimeout)
	if lastUpdateID > 0 {
		endpoint += fmt.Sprintf("&offset=%d", lastUpdateID+1)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, sanitizedTelegramError("create Telegram polling request", err, b.token)
	}

	resp, err := b.httpClient.Do(req)
	if err != nil {
		return nil, sanitizedTelegramError("poll Telegram updates", err, b.token)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read Telegram polling response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Telegram polling API returned HTTP status %d", resp.StatusCode)
	}

	var result TelegramResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode Telegram polling response: %w", err)
	}
	if !result.Ok {
		if result.Description == "" {
			return nil, errors.New("Telegram polling API rejected the request")
		}
		return nil, fmt.Errorf("Telegram polling API rejected the request: %s", result.Description)
	}

	return result.Result, nil
}

func (b *Bot) handleUpdate(ctx context.Context, update TelegramUpdate) error {
	code, ok := parseStartCode(update.Message.Text)
	if !ok {
		return nil
	}

	result, err := b.db.ExecContext(
		ctx,
		`WITH candidate AS (
			SELECT id
			FROM users
			WHERE telegram_link_code = $2
				AND telegram_link_expires_at > NOW()
				AND telegram_chat_id IS NULL
			ORDER BY id
			LIMIT 1
			FOR UPDATE
		)
		UPDATE users AS u
		SET telegram_chat_id = $1,
			telegram_link_code = NULL,
			telegram_link_expires_at = NULL,
			is_verified = TRUE
		FROM candidate
		WHERE u.id = candidate.id`,
		update.Message.Chat.ID,
		code,
	)
	if err != nil {
		return fmt.Errorf("save Telegram account link: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get Telegram account link update count: %w", err)
	}

	reply := "Код неверный или истёк"
	if rowsAffected == 1 {
		reply = "Аккаунт успешно привязан"
	} else if rowsAffected > 1 {
		return fmt.Errorf("link code unexpectedly updated %d accounts", rowsAffected)
	}

	if err := sendTelegramMessage(ctx, b.httpClient, b.apiBaseURL, b.token, update.Message.Chat.ID, reply); err != nil {
		log.Printf("Telegram reply to update %d failed: %v", update.UpdateID, err)
	}
	return nil
}

func parseStartCode(text string) (string, bool) {
	const commandPrefix = "/start "
	if !strings.HasPrefix(text, commandPrefix) {
		return "", false
	}
	code := strings.TrimSpace(strings.TrimPrefix(text, commandPrefix))
	return code, code != ""
}

func waitForRetry(ctx context.Context) bool {
	timer := time.NewTimer(pollRetryDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
