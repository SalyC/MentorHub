package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/SalyC/mentorhub/backend/internal/config"
	"github.com/SalyC/mentorhub/backend/internal/db"
	"github.com/SalyC/mentorhub/backend/internal/notification"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if cfg.Telegram.BotToken == "" {
		return errors.New("TELEGRAM_BOT_TOKEN must be configured")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbConn, err := db.New(ctx, cfg.DB)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer dbConn.Close()

	bot := notification.NewBot(cfg.Telegram.BotToken, dbConn)
	consumer := notification.NewConsumer(cfg.Kafka.Brokers, dbConn, cfg.Telegram.BotToken)
	log.Println("Starting Telegram bot and grade notification consumer")

	workerErrors := make(chan error, 3)
	go func() {
		workerErrors <- bot.Start(ctx)
	}()
	go func() {
		workerErrors <- consumer.Start(ctx)
	}()
	go func() {
		workerErrors <- notification.RunDeadlineReminders(ctx, dbConn, cfg.Telegram.BotToken)
	}()

	var workerErr error
	receivedResults := 0
	select {
	case <-ctx.Done():
	case err := <-workerErrors:
		receivedResults++
		if err == nil {
			err = errors.New("notification worker stopped unexpectedly")
		}
		workerErr = err
	}

	stop()
	for receivedResults < 3 {
		err := <-workerErrors
		receivedResults++
		if err != nil && workerErr == nil {
			workerErr = err
		}
	}
	if workerErr != nil {
		return fmt.Errorf("notification worker: %w", workerErr)
	}
	return nil
}
