package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func SendMessage(token string, chatID int64, text string) error {
	return SendMessageContext(context.Background(), token, chatID, text)
}

func SendMessageContext(ctx context.Context, token string, chatID int64, text string) error {
	return sendTelegramMessage(ctx, &http.Client{Timeout: 10 * time.Second}, telegramAPIDefaultURL, token, chatID, text)
}

type telegramAPIResult struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
}

func sendTelegramMessage(ctx context.Context, client *http.Client, apiBase, token string, chatID int64, text string) error {
	if token == "" {
		return errors.New("Telegram bot token is empty")
	}

	payload := struct {
		ChatID int64  `json:"chat_id"`
		Text   string `json:"text"`
	}{
		ChatID: chatID,
		Text:   text,
	}
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal Telegram message: %w", err)
	}

	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", strings.TrimRight(apiBase, "/"), token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(jsonPayload))
	if err != nil {
		return sanitizedTelegramError("create Telegram message request", err, token)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return sanitizedTelegramError("send Telegram message", err, token)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("read Telegram message response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram API returned HTTP status %d", resp.StatusCode)
	}

	var result telegramAPIResult
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("decode Telegram message response: %w", err)
	}
	if !result.OK {
		if result.Description == "" {
			return errors.New("Telegram API rejected the message")
		}
		return fmt.Errorf("Telegram API rejected the message: %s", result.Description)
	}

	return nil
}

func sanitizedTelegramError(operation string, err error, token string) error {
	message := err.Error()
	if token != "" {
		message = strings.ReplaceAll(message, token, "[REDACTED]")
	}
	return fmt.Errorf("%s: %s", operation, message)
}
