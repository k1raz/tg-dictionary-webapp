package telegram

import (
	"log/slog"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
)

type interactionLog struct {
	TelegramUserID int64
	Username       string
	UserID         string
	ChatID         int64
	Operation      string
	Query          string
	Word           string
	Translation    string
	ResultCount    int
	Error          string
}

func newInteractionLog(message *tgbotapi.Message) *interactionLog {
	event := &interactionLog{
		ChatID:    message.Chat.ID,
		Operation: "message",
		Query:     message.Text,
	}
	if message.From != nil {
		event.TelegramUserID = message.From.ID
		event.Username = message.From.UserName
	}
	return event
}

func (b *Bot) logInteraction(event *interactionLog, duration time.Duration, err error) {
	if event == nil {
		return
	}

	status := "ok"
	errorText := event.Error
	if err != nil {
		status = "error"
		errorText = err.Error()
	} else if errorText != "" {
		status = "handled_error"
	}

	b.logger.Info(
		"telegram interaction",
		slog.String("status", status),
		slog.String("operation", event.Operation),
		slog.Int64("telegram_user_id", event.TelegramUserID),
		slog.String("username", event.Username),
		slog.String("user_id", event.UserID),
		slog.Int64("chat_id", event.ChatID),
		slog.String("query", event.Query),
		slog.String("word", event.Word),
		slog.String("translation", event.Translation),
		slog.Int("result_count", event.ResultCount),
		slog.Int64("duration_ms", duration.Milliseconds()),
		slog.String("error", errorText),
	)
}

func fillLogFromSearchResult(event *interactionLog, result commands.SearchWordResult) {
	if event == nil {
		return
	}
	if result.Word != nil {
		event.Word = result.Word.Word
		event.Translation = result.Word.Translation
		return
	}
	if result.LexicalItem != nil {
		event.Word = result.LexicalItem.Text
		event.Translation = result.LexicalItem.Translation
	}
}
