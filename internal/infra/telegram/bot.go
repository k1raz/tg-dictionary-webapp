package telegram

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/k1raz/dictionary-tg/internal/app/commands"
	"github.com/k1raz/dictionary-tg/internal/app/services"
	"github.com/k1raz/dictionary-tg/internal/apperrors"
	"github.com/k1raz/dictionary-tg/internal/domain/lexical"
	"github.com/k1raz/dictionary-tg/internal/domain/word_entry"
	"github.com/k1raz/dictionary-tg/internal/infra/postgres"
	"github.com/k1raz/dictionary-tg/internal/ports"
)

type Bot struct {
	api         *tgbotapi.BotAPI
	users       *postgres.UserRepository
	words       ports.WordRepository
	addWord     *commands.AddWordUseCase
	searchWords *commands.SearchWordsUseCase
	exercises   *commands.GenerateExerciseUseCase
	sentences   *commands.GenerateSentenceExerciseUseCase
	reviewWord  *commands.ReviewWordUseCase
	reminders   ports.ReviewReminderRepository
	lexical     *commands.UpsertLexicalItemUseCase
	lexicalRepo ports.LexicalItemRepository
	embedder    ports.EmbeddingService
	checker     ports.ExerciseAnswerChecker
	translator  ports.TextTranslator
	logger      *slog.Logger

	mu                                sync.Mutex
	pendingAnswers                    map[int64]pendingExerciseAnswer
	pendingActions                    map[int64]pendingInputAction
	corrections                       map[int64]translationCorrectionTarget
	untranslatedExerciseDisabledUntil time.Time
	reminderInterval                  time.Duration
	reminderBatchSize                 int
}

type ReviewReminderConfig struct {
	Interval  time.Duration
	BatchSize int
}

type pendingExerciseAnswer struct {
	ExerciseType  string
	SourceWord    string
	CorrectAnswer string
	Explanation   string
	EntityID      uuid.UUID
	RequiredWords []string
	Translations  []string
}

type pendingInputAction struct {
	Command string
	Prompt  string
}

type translationCorrectionTarget struct {
	EntityType  string
	WordID      uuid.UUID
	Text        string
	Explanation string
	Example     string
	Level       string
	Topic       string
}

type untranslatedExerciseCandidates interface {
	ListUntranslatedExerciseCandidates(ctx context.Context, limit int) ([]lexical.LexicalItem, error)
}

type translationOutboxEnqueuer interface {
	EnqueueTranslationOutbox(ctx context.Context, item lexical.LexicalItem, reason string) error
}

type invalidTranslationOutboxEnqueuer interface {
	EnqueueInvalidTranslationOutbox(ctx context.Context, item lexical.LexicalItem, reason string) error
}

func NewBot(
	token string,
	users *postgres.UserRepository,
	words ports.WordRepository,
	addWord *commands.AddWordUseCase,
	searchWords *commands.SearchWordsUseCase,
	exercises *commands.GenerateExerciseUseCase,
	sentences *commands.GenerateSentenceExerciseUseCase,
	reviewWord *commands.ReviewWordUseCase,
	lexical *commands.UpsertLexicalItemUseCase,
	lexicalRepo ports.LexicalItemRepository,
	embedder ports.EmbeddingService,
	checker ports.ExerciseAnswerChecker,
	translator ports.TextTranslator,
	logger *slog.Logger,
) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("create telegram bot: %w", err)
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &Bot{
		api:            api,
		users:          users,
		words:          words,
		addWord:        addWord,
		searchWords:    searchWords,
		exercises:      exercises,
		sentences:      sentences,
		reviewWord:     reviewWord,
		lexical:        lexical,
		lexicalRepo:    lexicalRepo,
		embedder:       embedder,
		checker:        checker,
		translator:     translator,
		logger:         logger,
		pendingAnswers: make(map[int64]pendingExerciseAnswer),
		pendingActions: make(map[int64]pendingInputAction),
		corrections:    make(map[int64]translationCorrectionTarget),
	}, nil
}

func (b *Bot) WithReviewReminders(reminders ports.ReviewReminderRepository, config ReviewReminderConfig) *Bot {
	b.reminders = reminders
	b.reminderInterval = config.Interval
	if b.reminderInterval <= 0 {
		b.reminderInterval = 10 * time.Minute
	}
	b.reminderBatchSize = config.BatchSize
	if b.reminderBatchSize <= 0 {
		b.reminderBatchSize = 100
	}
	return b
}

func (b *Bot) Run(ctx context.Context) error {
	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 30

	updates := b.api.GetUpdatesChan(updateConfig)
	b.logger.Info("telegram bot started", "username", b.api.Self.UserName)
	if b.reminders != nil {
		go b.runReviewReminderLoop(ctx)
	}

	for {
		select {
		case <-ctx.Done():
			b.api.StopReceivingUpdates()
			return ctx.Err()
		case update := <-updates:
			if update.CallbackQuery != nil {
				if err := b.handleCallback(ctx, update.CallbackQuery); err != nil {
					b.logger.Error("handle telegram callback", "error", err)
					if update.CallbackQuery.Message != nil {
						_ = b.replyWithMenu(update.CallbackQuery.Message.Chat.ID, apperrors.UserMessage(err, "Не смог обработать кнопку: "+err.Error()))
					}
				}
				continue
			}
			if update.Message != nil {
				if err := b.handleMessage(ctx, update.Message); err != nil {
					b.logger.Error("handle telegram message", "error", err)
					_ = b.replyWithMenu(update.Message.Chat.ID, apperrors.UserMessage(err, "Не смог обработать команду: "+err.Error()))
				}
			}
		}
	}
}

func (b *Bot) runReviewReminderLoop(ctx context.Context) {
	interval := b.reminderInterval
	if interval <= 0 {
		interval = 10 * time.Minute
	}

	timer := time.NewTimer(0)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			b.sendDueReviewReminders(ctx)
			timer.Reset(interval)
		}
	}
}

func (b *Bot) sendDueReviewReminders(ctx context.Context) {
	reminders, err := b.reminders.ListDueReminderUsers(ctx, b.reminderBatchSize)
	if err != nil {
		b.logger.Error("list due review reminders", "error", err)
		return
	}

	for _, reminder := range reminders {
		if reminder.TelegramUserID == 0 || reminder.DueCount <= 0 {
			continue
		}
		msg := tgbotapi.NewMessage(reminder.TelegramUserID, renderReviewReminder(reminder.DueCount))
		msg.ParseMode = "Markdown"
		msg.ReplyMarkup = mainMenuKeyboard()
		if _, err := b.api.Send(msg); err != nil {
			b.logger.Error("send due review reminder", "error", err, "telegram_user_id", reminder.TelegramUserID, "user_id", reminder.UserID.String())
			continue
		}
		if err := b.reminders.MarkDueRemindersSent(ctx, reminder.UserID, time.Now().UTC()); err != nil {
			b.logger.Error("mark due review reminder sent", "error", err, "user_id", reminder.UserID.String())
		}
	}
}

func (b *Bot) handleMessage(ctx context.Context, message *tgbotapi.Message) error {
	startedAt := time.Now()
	logEvent := newInteractionLog(message)
	var err error
	defer func() {
		b.logInteraction(logEvent, time.Since(startedAt), err)
	}()

	if message.From == nil {
		return nil
	}

	user, err := b.users.GetOrCreateByTelegramID(
		ctx,
		message.From.ID,
		message.From.UserName,
		message.From.FirstName,
		message.From.LastName,
	)
	if err != nil {
		return err
	}
	logEvent.UserID = user.ID.String()

	if !message.IsCommand() {
		if b.hasPendingAnswer(message.Chat.ID) {
			logEvent.Operation = "exercise_answer"
			err = b.handleExerciseAnswer(ctx, user.ID, message.Chat.ID, message.Text, logEvent)
			return err
		}
		if action, ok := b.popPendingAction(message.Chat.ID); ok {
			logEvent.Operation = action.Command
			logEvent.Query = strings.TrimSpace(message.Text)
			err = b.handleCommand(ctx, user.ID, message.Chat.ID, action.Command, strings.TrimSpace(message.Text), logEvent)
			return err
		}
		logEvent.Operation = "unknown_text"
		err = b.replyWithMenu(message.Chat.ID, "Выбери действие кнопкой ниже или напиши команду.\n\n"+helpText())
		return err
	}

	command := message.Command()
	args := strings.TrimSpace(message.CommandArguments())
	logEvent.Operation = command
	logEvent.Query = args
	err = b.handleCommand(ctx, user.ID, message.Chat.ID, command, args, logEvent)
	return err
}

func (b *Bot) handleCallback(ctx context.Context, query *tgbotapi.CallbackQuery) error {
	if query.Message == nil || query.From == nil {
		return nil
	}
	callback := tgbotapi.NewCallback(query.ID, "")
	if _, err := b.api.Request(callback); err != nil {
		b.logger.Error("answer callback query", "error", err)
	}

	user, err := b.users.GetOrCreateByTelegramID(
		ctx,
		query.From.ID,
		query.From.UserName,
		query.From.FirstName,
		query.From.LastName,
	)
	if err != nil {
		return err
	}

	logEvent := newInteractionLog(query.Message)
	logEvent.TelegramUserID = query.From.ID
	logEvent.Username = query.From.UserName
	logEvent.UserID = user.ID.String()
	logEvent.Operation = "button_" + query.Data
	logEvent.Query = query.Data

	switch query.Data {
	case "exercise":
		b.clearPendingState(query.Message.Chat.ID)
		return b.handleCommand(ctx, user.ID, query.Message.Chat.ID, "exercise", "", logEvent)
	case "invalid_exercise_word":
		return b.handleInvalidExerciseWord(ctx, query.Message.Chat.ID)
	case "add":
		b.setPendingAction(query.Message.Chat.ID, pendingInputAction{Command: "add"})
		return b.replyWithMenu(query.Message.Chat.ID, "Напиши слово или строку в формате:\nword | translation(optional) | explanation(optional) | example(optional)")
	case "search":
		b.setPendingAction(query.Message.Chat.ID, pendingInputAction{Command: "search"})
		return b.replyWithMenu(query.Message.Chat.ID, "Напиши запрос для поиска.")
	case "fix_translation":
		target, ok := b.getCorrectionTarget(query.Message.Chat.ID)
		if !ok {
			return b.replyWithMenu(query.Message.Chat.ID, "Нет активного результата поиска для исправления. Сначала нажми Поиск.")
		}
		b.setPendingAction(query.Message.Chat.ID, pendingInputAction{Command: "fix_translation"})
		return b.replyWithMenu(query.Message.Chat.ID, fmt.Sprintf(
			"Напиши правильный перевод для *%s* одним сообщением.",
			escapeMarkdown(target.Text),
		))
	case "review_word":
		b.setPendingAction(query.Message.Chat.ID, pendingInputAction{Command: "review_word"})
		return b.replyWithMenu(query.Message.Chat.ID, "Напиши слово или смысловой запрос для повторения.")
	default:
		return b.replyWithMenu(query.Message.Chat.ID, "Неизвестная кнопка.")
	}
}

func (b *Bot) handleCommand(ctx context.Context, userID uuid.UUID, chatID int64, command, args string, logEvent *interactionLog) error {
	switch command {
	case "start", "help":
		b.clearPendingState(chatID)
		return b.replyWithMenu(chatID, helpText())
	case "add":
		input, err := parseAddWord(userID, args)
		if err != nil {
			logEvent.Error = err.Error()
			return b.replyWithMenu(chatID, err.Error()+"\n\n"+addHelpText())
		}
		logEvent.Word = input.Word
		logEvent.Translation = input.Translation
		output, err := b.addWord.Execute(ctx, input)
		if err != nil {
			return err
		}
		logEvent.Word = output.Word.Word
		logEvent.Translation = output.Word.Translation
		return b.replyWithMenu(chatID, renderAddWord(output))
	case "search":
		if args == "" {
			return b.replyWithMenu(chatID, "Напиши запрос после /search, например:\n/search перенести встречу")
		}
		output, err := b.searchWords.Execute(ctx, commands.SearchWordsInput{
			UserID: userID,
			Query:  args,
			Mode:   commands.SearchModeMixed,
			Limit:  5,
		})
		if err != nil {
			return err
		}
		if len(output.Results) == 0 {
			added, err := b.addWord.Execute(ctx, commands.AddWordInput{UserID: userID, Word: args})
			if err != nil {
				return err
			}
			logEvent.Word = added.Word.Word
			logEvent.Translation = added.Word.Translation
			logEvent.ResultCount = 1
			b.setCorrectionTarget(chatID, translationCorrectionTarget{
				EntityType:  services.EntityTypeWordEntry,
				WordID:      added.Word.ID,
				Text:        added.Word.Word,
				Explanation: added.Word.Explanation,
				Example:     added.Word.Example,
				Level:       added.Word.Level,
				Topic:       added.Word.Topic,
			})
			return b.replyWithKeyboard(chatID, renderAutoAddedSearchResult(added.Word), searchResultKeyboard())
		}
		logEvent.ResultCount = len(output.Results)
		fillLogFromSearchResult(logEvent, output.Results[0])
		b.setCorrectionTarget(chatID, correctionTargetFromSearchResult(output.Results[0]))
		return b.replyWithKeyboard(chatID, renderSearch(output), searchResultKeyboard())
	case "exercise", "exersize":
		if args == "" {
			if handled, err := b.trySendUntranslatedWordExercise(ctx, chatID, logEvent); handled || err != nil {
				return err
			}
			output, err := b.sentences.Execute(ctx, commands.GenerateSentenceExerciseInput{UserID: userID})
			if err != nil {
				logEvent.Error = err.Error()
				return b.replyWithMenu(chatID, "Пока нет слов для упражнения. Добавь первое слово через кнопку ниже или дождись наполнения общей базы.")
			}
			requiredWords := make([]string, 0, len(output.Words))
			translations := make([]string, 0, len(output.Words))
			for _, word := range output.Words {
				requiredWords = append(requiredWords, word.Word)
				translations = append(translations, word.Translation)
			}
			b.setPendingAnswer(chatID, pendingExerciseAnswer{
				ExerciseType:  string(output.Exercise.Type),
				CorrectAnswer: output.Exercise.CorrectAnswer,
				Explanation:   output.Exercise.Explanation,
				RequiredWords: requiredWords,
				Translations:  translations,
			})
			logEvent.Word = strings.Join(requiredWords, ", ")
			logEvent.Translation = strings.Join(translations, ", ")
			return b.replyWithKeyboard(chatID, renderGeneratedExercisePrompt(&output.Exercise, requiredWords, translations), exerciseKeyboard())
		}
		found, err := b.findTopWord(ctx, userID, args)
		if err != nil {
			return err
		}
		if found == nil {
			return b.replyWithMenu(chatID, "Не нашел подходящее слово в твоем словаре.")
		}
		fillLogFromSearchResult(logEvent, *found)
		ex, err := b.exercises.Execute(ctx, commands.GenerateExerciseInput{
			UserID:     userID,
			EntityID:   found.Word.ID,
			EntityType: services.EntityTypeWordEntry,
			Topic:      found.Word.Topic,
			Level:      found.Word.Level,
		})
		if err != nil {
			return err
		}
		b.setPendingAnswer(chatID, pendingExerciseAnswer{
			ExerciseType:  string(ex.Type),
			SourceWord:    found.Word.Word,
			CorrectAnswer: ex.CorrectAnswer,
			Explanation:   ex.Explanation,
		})
		return b.replyWithKeyboard(chatID, renderExercisePrompt(found.Word.Word, ex), exerciseKeyboard())
	case "review_word", "reviewword":
		if args == "" {
			return b.replyWithMenu(chatID, "Напиши слово или смысловой запрос после /review_word, например:\n/review_word negotiate")
		}
		found, err := b.findTopWordMixed(ctx, userID, args)
		if err != nil {
			return err
		}
		if found == nil {
			added, err := b.addWord.Execute(ctx, commands.AddWordInput{UserID: userID, Word: args})
			if err != nil {
				return err
			}
			item, err := b.reviewWord.Schedule(ctx, userID, added.Word.ID, time.Now().Add(24*time.Hour))
			if err != nil {
				return err
			}
			logEvent.Word = added.Word.Word
			logEvent.Translation = added.Word.Translation
			return b.replyWithMenu(chatID, renderReviewScheduled(added.Word.Word, item.DueAt))
		}
		fillLogFromSearchResult(logEvent, *found)
		word, err := b.ensurePersonalWord(ctx, userID, found)
		if err != nil {
			return err
		}
		logEvent.Word = word.Word
		logEvent.Translation = word.Translation
		item, err := b.reviewWord.Schedule(ctx, userID, word.ID, time.Now().Add(24*time.Hour))
		if err != nil {
			return err
		}
		return b.replyWithMenu(chatID, renderReviewScheduled(word.Word, item.DueAt))
	case "fix_translation":
		target, ok := b.getCorrectionTarget(chatID)
		if !ok {
			return b.replyWithMenu(chatID, "Нет активного результата поиска для исправления. Сначала нажми Поиск.")
		}
		translation := strings.TrimSpace(args)
		if translation == "" {
			b.setPendingAction(chatID, pendingInputAction{Command: "fix_translation"})
			return b.replyWithMenu(chatID, "Перевод не должен быть пустым. Напиши правильный перевод.")
		}
		if err := b.applyTranslationCorrection(ctx, target, translation); err != nil {
			return err
		}
		b.clearCorrectionTarget(chatID)
		logEvent.Word = target.Text
		logEvent.Translation = translation
		return b.replyWithMenu(chatID, fmt.Sprintf("Обновил перевод:\n*%s* - %s", escapeMarkdown(target.Text), escapeMarkdown(translation)))
	default:
		return b.replyWithMenu(chatID, "Неизвестная команда.\n\n"+helpText())
	}
}

func (b *Bot) setPendingAnswer(chatID int64, answer pendingExerciseAnswer) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.pendingActions, chatID)
	b.pendingAnswers[chatID] = answer
}

func (b *Bot) setPendingAction(chatID int64, action pendingInputAction) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.pendingAnswers, chatID)
	b.pendingActions[chatID] = action
}

func (b *Bot) clearPendingState(chatID int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.pendingAnswers, chatID)
	delete(b.pendingActions, chatID)
}

func (b *Bot) setCorrectionTarget(chatID int64, target translationCorrectionTarget) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.corrections[chatID] = target
}

func (b *Bot) getCorrectionTarget(chatID int64) (translationCorrectionTarget, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	target, ok := b.corrections[chatID]
	return target, ok
}

func (b *Bot) clearCorrectionTarget(chatID int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.corrections, chatID)
}

func (b *Bot) isUntranslatedExerciseCircuitOpen() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return time.Now().Before(b.untranslatedExerciseDisabledUntil)
}

func (b *Bot) openUntranslatedExerciseCircuit(duration time.Duration) {
	if duration <= 0 {
		duration = 30 * time.Minute
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	until := time.Now().Add(duration)
	if until.After(b.untranslatedExerciseDisabledUntil) {
		b.untranslatedExerciseDisabledUntil = until
	}
}

func (b *Bot) popPendingAction(chatID int64) (pendingInputAction, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	action, ok := b.pendingActions[chatID]
	if ok {
		delete(b.pendingActions, chatID)
	}
	return action, ok
}

func (b *Bot) hasPendingAnswer(chatID int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	_, ok := b.pendingAnswers[chatID]
	return ok
}

func (b *Bot) popPendingAnswer(chatID int64) (pendingExerciseAnswer, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	answer, ok := b.pendingAnswers[chatID]
	if ok {
		delete(b.pendingAnswers, chatID)
	}
	return answer, ok
}

func (b *Bot) handleExerciseAnswer(ctx context.Context, userID uuid.UUID, chatID int64, userAnswer string, logEvent *interactionLog) error {
	expected, ok := b.popPendingAnswer(chatID)
	if !ok {
		return b.reply(chatID, "Напиши команду.\n\n"+helpText())
	}
	logEvent.Word = strings.Join(expected.RequiredWords, ", ")
	logEvent.Translation = strings.Join(expected.Translations, ", ")
	learned := false

	if expected.ExerciseType == "untranslated_word_translation" {
		return b.handleUntranslatedWordAnswer(ctx, chatID, userAnswer, expected, logEvent)
	}

	if len(expected.RequiredWords) > 0 && b.checker != nil {
		localResult := localSentenceValidationForType(userAnswer, expected.RequiredWords, expected.ExerciseType)
		if !localResult.UsesWords && b.embedder != nil {
			enrichedResult, err := b.applySemanticAlternatives(ctx, userID, userAnswer, expected.RequiredWords, localResult)
			if err == nil {
				localResult = enrichedResult
			} else {
				b.logger.Error("semantic alternatives failed", "error", err)
			}
		}
		result, err := b.checker.CheckSentenceExercise(ctx, ports.SentenceExerciseCheckInput{
			Answer:        userAnswer,
			RequiredWords: expected.RequiredWords,
		})
		if err == nil {
			merged := mergeCheckResults(localResult, result)
			if merged.IsCorrect {
				b.learnFromCorrectExerciseAnswer(userAnswer)
				learned = true
			}
			return b.replyWithKeyboard(chatID, renderGrammarCheckResult(userAnswer, expected, &merged), exerciseKeyboard())
		}
		b.logger.Error("grammar check failed, falling back to local check", "error", err)
		if !localResult.IsCorrect {
			return b.replyWithKeyboard(chatID, renderGrammarCheckResult(userAnswer, expected, &localResult), exerciseKeyboard())
		}
		b.learnFromCorrectExerciseAnswer(userAnswer)
		learned = true
	}

	if !learned && isExerciseAnswerCorrect(userAnswer, expected) {
		b.learnFromCorrectExerciseAnswer(userAnswer)
	}
	return b.replyWithKeyboard(chatID, renderExerciseResult(userAnswer, expected), exerciseKeyboard())
}

func (b *Bot) findTopWord(ctx context.Context, userID uuid.UUID, query string) (*commands.SearchWordResult, error) {
	output, err := b.searchWords.Execute(ctx, commands.SearchWordsInput{
		UserID: userID,
		Query:  query,
		Mode:   commands.SearchModeUserOnly,
		Limit:  1,
	})
	if err != nil {
		return nil, err
	}
	if len(output.Results) == 0 {
		return nil, nil
	}
	return &output.Results[0], nil
}

func (b *Bot) findTopWordMixed(ctx context.Context, userID uuid.UUID, query string) (*commands.SearchWordResult, error) {
	output, err := b.searchWords.Execute(ctx, commands.SearchWordsInput{
		UserID: userID,
		Query:  query,
		Mode:   commands.SearchModeMixed,
		Limit:  1,
	})
	if err != nil {
		return nil, err
	}
	if len(output.Results) == 0 {
		return nil, nil
	}
	return &output.Results[0], nil
}

func (b *Bot) ensurePersonalWord(ctx context.Context, userID uuid.UUID, result *commands.SearchWordResult) (*word_entry.WordEntry, error) {
	if result.Word != nil {
		return result.Word, nil
	}
	if result.LexicalItem == nil {
		return nil, fmt.Errorf("search result has no word")
	}

	added, err := b.addWord.Execute(ctx, commands.AddWordInput{
		UserID:      userID,
		Word:        result.LexicalItem.Text,
		Translation: result.LexicalItem.Translation,
		Explanation: result.LexicalItem.Explanation,
		Example:     result.LexicalItem.Example,
		Level:       result.LexicalItem.Level,
		Topic:       result.LexicalItem.Topic,
	})
	if err != nil {
		return nil, err
	}
	return &added.Word, nil
}

func correctionTargetFromSearchResult(result commands.SearchWordResult) translationCorrectionTarget {
	if result.Word != nil {
		return translationCorrectionTarget{
			EntityType:  services.EntityTypeWordEntry,
			WordID:      result.Word.ID,
			Text:        result.Word.Word,
			Explanation: result.Word.Explanation,
			Example:     result.Word.Example,
			Level:       result.Word.Level,
			Topic:       result.Word.Topic,
		}
	}
	if result.LexicalItem != nil {
		return translationCorrectionTarget{
			EntityType:  services.EntityTypeLexicalItem,
			Text:        result.LexicalItem.Text,
			Explanation: result.LexicalItem.Explanation,
			Example:     result.LexicalItem.Example,
			Level:       result.LexicalItem.Level,
			Topic:       result.LexicalItem.Topic,
		}
	}
	return translationCorrectionTarget{}
}

func (b *Bot) applyTranslationCorrection(ctx context.Context, target translationCorrectionTarget, translation string) error {
	switch target.EntityType {
	case services.EntityTypeWordEntry:
		word, err := b.words.GetByID(ctx, target.WordID)
		if err != nil {
			return err
		}
		word.Translation = translation
		word.UpdatedAt = time.Now().UTC()
		return b.words.Save(ctx, *word)
	case services.EntityTypeLexicalItem:
		_, err := b.lexical.Execute(ctx, commands.UpsertLexicalItemInput{
			Text:        target.Text,
			Translation: translation,
			Explanation: target.Explanation,
			Example:     target.Example,
			Level:       target.Level,
			Topic:       target.Topic,
		})
		return err
	default:
		return fmt.Errorf("unsupported correction target: %s", target.EntityType)
	}
}

func (b *Bot) trySendUntranslatedWordExercise(ctx context.Context, chatID int64, logEvent *interactionLog) (bool, error) {
	if b.isUntranslatedExerciseCircuitOpen() {
		return false, nil
	}
	if !oneIn(3) {
		return false, nil
	}
	repo, ok := b.untranslatedLexicalRepo()
	if !ok {
		return false, nil
	}
	candidates, err := repo.ListUntranslatedExerciseCandidates(ctx, 10)
	if err != nil || len(candidates) == 0 {
		return false, err
	}
	item := candidates[0]
	b.setPendingAnswer(chatID, pendingExerciseAnswer{
		ExerciseType:  "untranslated_word_translation",
		CorrectAnswer: "",
		EntityID:      item.ID,
		RequiredWords: []string{item.Text},
	})
	logEvent.Word = item.Text
	return true, b.replyWithKeyboard(chatID, renderUntranslatedWordExercisePrompt(item.Text), untranslatedExerciseKeyboard())
}

func (b *Bot) untranslatedLexicalRepo() (untranslatedExerciseCandidates, bool) {
	if b.lexicalRepo == nil {
		return nil, false
	}
	if repo, ok := b.lexicalRepo.(untranslatedExerciseCandidates); ok {
		return repo, true
	}
	return nil, false
}

func (b *Bot) handleUntranslatedWordAnswer(ctx context.Context, chatID int64, userAnswer string, expected pendingExerciseAnswer, logEvent *interactionLog) error {
	userTranslation := strings.TrimSpace(userAnswer)
	if userTranslation == "" {
		return b.replyWithKeyboard(chatID, "Напиши перевод одним сообщением.", exerciseKeyboard())
	}
	word := ""
	if len(expected.RequiredWords) > 0 {
		word = expected.RequiredWords[0]
	}
	machineTranslation := ""
	if b.translator != nil {
		translated, err := b.translator.TranslateText(ctx, word, "en", "ru")
		if err != nil {
			b.deferUntranslatedWord(ctx, expected, "translate failed: "+err.Error())
			b.openUntranslatedExerciseCircuit(30 * time.Minute)
			return b.replyWithKeyboard(chatID, "Переводчик сейчас недоступен. Я отложил это слово в очередь и временно буду давать другие типы упражнений.", exerciseKeyboard())
		}
		machineTranslation = strings.TrimSpace(translated)
	}
	if machineTranslation == "" || strings.EqualFold(machineTranslation, word) {
		b.deferUntranslatedWord(ctx, expected, "empty or identical machine translation")
		b.openUntranslatedExerciseCircuit(30 * time.Minute)
		return b.replyWithKeyboard(chatID, "Переводчик сейчас не дал эталонный перевод. Я отложил слово в очередь и временно переключусь на другие упражнения.", exerciseKeyboard())
	}

	similar, score, err := b.translationsSimilar(ctx, userTranslation, machineTranslation)
	if err != nil {
		return err
	}
	if !similar {
		return b.replyWithKeyboard(chatID, fmt.Sprintf(
			"Неверно.\nТвой ответ: %s\nВариант переводчика: %s\nСхожесть: %.2f",
			escapeMarkdown(userTranslation),
			escapeMarkdown(machineTranslation),
			score,
		), exerciseKeyboard())
	}

	combined := mergeTranslations(userTranslation, machineTranslation)
	if _, err := b.lexical.Execute(ctx, commands.UpsertLexicalItemInput{
		Text:        word,
		Translation: combined,
	}); err != nil {
		return err
	}
	logEvent.Translation = combined
	return b.replyWithKeyboard(chatID, fmt.Sprintf(
		"Верно.\nСохранил перевод: *%s* - %s",
		escapeMarkdown(word),
		escapeMarkdown(combined),
	), exerciseKeyboard())
}

func (b *Bot) deferUntranslatedWord(ctx context.Context, expected pendingExerciseAnswer, reason string) {
	repo, ok := b.lexicalRepo.(translationOutboxEnqueuer)
	if !ok {
		return
	}
	word := ""
	if len(expected.RequiredWords) > 0 {
		word = strings.TrimSpace(expected.RequiredWords[0])
	}
	if word == "" || expected.EntityID == uuid.Nil {
		return
	}
	item := lexical.LexicalItem{
		ID:   expected.EntityID,
		Text: word,
	}
	if err := repo.EnqueueTranslationOutbox(ctx, item, reason); err != nil {
		b.logger.Error("enqueue untranslated exercise word", "word", word, "error", err)
	}
}

func (b *Bot) handleInvalidExerciseWord(ctx context.Context, chatID int64) error {
	expected, ok := b.getPendingAnswer(chatID)
	if !ok || expected.ExerciseType != "untranslated_word_translation" {
		return b.replyWithKeyboard(chatID, "Нет активного упражнения со словом без перевода.", exerciseKeyboard())
	}
	if err := b.deferInvalidUntranslatedWord(ctx, expected, "marked invalid by user from exercise"); err != nil {
		return err
	}
	b.clearPendingState(chatID)
	b.openUntranslatedExerciseCircuit(10 * time.Minute)
	return b.replyWithKeyboard(chatID, "Отправил слово в очередь проверки. Если переводчик не сможет его перевести, воркер удалит его из базы.", exerciseKeyboard())
}

func (b *Bot) getPendingAnswer(chatID int64) (pendingExerciseAnswer, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	answer, ok := b.pendingAnswers[chatID]
	return answer, ok
}

func (b *Bot) deferInvalidUntranslatedWord(ctx context.Context, expected pendingExerciseAnswer, reason string) error {
	repo, ok := b.lexicalRepo.(invalidTranslationOutboxEnqueuer)
	if !ok {
		return nil
	}
	word := ""
	if len(expected.RequiredWords) > 0 {
		word = strings.TrimSpace(expected.RequiredWords[0])
	}
	if word == "" || expected.EntityID == uuid.Nil {
		return nil
	}
	item := lexical.LexicalItem{
		ID:   expected.EntityID,
		Text: word,
	}
	if err := repo.EnqueueInvalidTranslationOutbox(ctx, item, reason); err != nil {
		return err
	}
	return nil
}

func (b *Bot) translationsSimilar(ctx context.Context, userTranslation, machineTranslation string) (bool, float64, error) {
	if b.embedder == nil {
		return strings.EqualFold(userTranslation, machineTranslation), 0, nil
	}
	userVector, err := b.embedder.EmbedText(ctx, userTranslation)
	if err != nil {
		return false, 0, err
	}
	machineVector, err := b.embedder.EmbedText(ctx, machineTranslation)
	if err != nil {
		return false, 0, err
	}
	score := cosine(userVector, machineVector)
	return score >= 0.72, score, nil
}

func mergeTranslations(values ...string) string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			key := strings.ToLower(part)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			result = append(result, part)
		}
	}
	return strings.Join(result, ", ")
}

func oneIn(n int64) bool {
	if n <= 1 {
		return true
	}
	value, err := rand.Int(rand.Reader, big.NewInt(n))
	if err != nil {
		return time.Now().UnixNano()%n == 0
	}
	return value.Int64() == 0
}

func (b *Bot) learnFromCorrectExerciseAnswer(answer string) {
	if b.lexical == nil {
		return
	}
	words := learningWords(answer, 8)
	if len(words) == 0 {
		return
	}

	go func(words []string) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		for _, word := range words {
			translation := ""
			if b.translator != nil {
				translated, err := b.translator.TranslateText(ctx, word, "en", "ru")
				if err == nil {
					translation = strings.TrimSpace(translated)
				} else {
					b.logger.Error("translate learned word", "word", word, "error", err)
				}
			}
			if strings.EqualFold(translation, word) {
				translation = ""
			}
			item, err := b.lexical.Execute(ctx, commands.UpsertLexicalItemInput{
				Text:        word,
				Translation: translation,
			})
			if err != nil {
				b.logger.Error("save learned lexical item", "word", word, "translation", translation, "error", err)
				continue
			}
			if item != nil && strings.TrimSpace(item.Translation) == "" {
				b.deferLexicalItemTranslation(ctx, *item, "learned word has no translation")
			}
			b.logger.Info("learned lexical item from correct exercise answer", "word", word, "translation", translation)
		}
	}(words)
}

func (b *Bot) deferLexicalItemTranslation(ctx context.Context, item lexical.LexicalItem, reason string) {
	repo, ok := b.lexicalRepo.(translationOutboxEnqueuer)
	if !ok {
		return
	}
	if strings.TrimSpace(item.Text) == "" || item.ID == uuid.Nil {
		return
	}
	if err := repo.EnqueueTranslationOutbox(ctx, item, reason); err != nil {
		b.logger.Error("enqueue lexical item translation", "word", item.Text, "error", err)
	}
}

func learningWords(answer string, limit int) []string {
	if limit <= 0 {
		limit = 8
	}
	tokens := englishTokens(answer)
	words := make([]string, 0, min(limit, len(tokens)))
	seen := make(map[string]struct{}, len(tokens))
	for _, token := range tokens {
		word := normalizeLearningWord(token)
		if word == "" {
			continue
		}
		if _, ok := seen[word]; ok {
			continue
		}
		seen[word] = struct{}{}
		words = append(words, word)
		if len(words) >= limit {
			break
		}
	}
	return words
}

func normalizeLearningWord(word string) string {
	word = strings.ToLower(strings.Trim(word, "'"))
	word = strings.TrimSuffix(word, "'s")
	word = strings.TrimSuffix(word, "'re")
	word = strings.TrimSuffix(word, "'ve")
	word = strings.TrimSuffix(word, "'ll")
	word = strings.TrimSuffix(word, "'d")
	word = strings.TrimSuffix(word, "n't")
	word = normalizeEnglishWordForm(word)
	if len(word) < 3 {
		return ""
	}
	if _, ok := learningStopWords[word]; ok {
		return ""
	}
	return word
}

var learningStopWords = map[string]struct{}{
	"the": {}, "and": {}, "for": {}, "with": {}, "that": {}, "this": {}, "you": {}, "your": {},
	"are": {}, "was": {}, "were": {}, "has": {}, "have": {}, "had": {}, "not": {}, "but": {},
	"she": {}, "him": {}, "her": {}, "his": {}, "they": {}, "them": {}, "our": {}, "out": {},
	"from": {}, "into": {}, "about": {}, "what": {}, "when": {}, "where": {}, "why": {}, "how": {},
}

func (b *Bot) reply(chatID int64, text string) error {
	return b.replyWithKeyboard(chatID, text, nil)
}

func (b *Bot) replyWithMenu(chatID int64, text string) error {
	return b.replyWithKeyboard(chatID, text, mainMenuKeyboard())
}

func (b *Bot) replyWithKeyboard(chatID int64, text string, keyboard *tgbotapi.InlineKeyboardMarkup) error {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	if keyboard != nil {
		msg.ReplyMarkup = keyboard
	}
	_, err := b.api.Send(msg)
	return err
}

func mainMenuKeyboard() *tgbotapi.InlineKeyboardMarkup {
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Упражнение", "exercise"),
			tgbotapi.NewInlineKeyboardButtonData("Добавить", "add"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Поиск", "search"),
			tgbotapi.NewInlineKeyboardButtonData("Повторить", "review_word"),
		),
	)
	return &keyboard
}

func searchResultKeyboard() *tgbotapi.InlineKeyboardMarkup {
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Перевод неверный", "fix_translation"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Упражнение", "exercise"),
			tgbotapi.NewInlineKeyboardButtonData("Поиск", "search"),
		),
	)
	return &keyboard
}

func exerciseKeyboard() *tgbotapi.InlineKeyboardMarkup {
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Следующее упражнение", "exercise"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Добавить", "add"),
			tgbotapi.NewInlineKeyboardButtonData("Поиск", "search"),
			tgbotapi.NewInlineKeyboardButtonData("Повторить", "review_word"),
		),
	)
	return &keyboard
}

func untranslatedExerciseKeyboard() *tgbotapi.InlineKeyboardMarkup {
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Слово неверное", "invalid_exercise_word"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Следующее упражнение", "exercise"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("Добавить", "add"),
			tgbotapi.NewInlineKeyboardButtonData("Поиск", "search"),
			tgbotapi.NewInlineKeyboardButtonData("Повторить", "review_word"),
		),
	)
	return &keyboard
}

func helpText() string {
	return strings.Join([]string{
		"Выбери действие кнопкой ниже.",
		"",
		"Добавить: отправь слово или строку вида:",
		"word | translation(optional) | explanation(optional) | example(optional)",
		"",
		"Поиск и повторение: после кнопки отправь обычный текстовый запрос.",
	}, "\n")
}

func addHelpText() string {
	return "Формат:\n/add word | translation(optional) | explanation(optional) | example(optional) | note(optional) | level(optional) | topic(optional)"
}
