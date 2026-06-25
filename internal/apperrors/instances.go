package apperrors

const (
	CodeWordRequired             Code = "word_required"
	CodeSourceNameRequired       Code = "source_name_required"
	CodeJSONCorpusReaderRequired Code = "json_corpus_reader_required"
	CodeFileOrDirRequired        Code = "file_or_dir_required"
	CodeDatabaseURLRequired      Code = "database_url_required"
	CodeTelegramTokenRequired    Code = "telegram_token_required"
	CodeOpenAIAPIKeyRequired     Code = "openai_api_key_required"
)

var (
	ErrWordRequired             = NewUserInput(CodeWordRequired, "word is required")
	ErrSourceNameRequired       = NewUserInput(CodeSourceNameRequired, "source name is required")
	ErrJSONCorpusReaderRequired = NewUserInput(CodeJSONCorpusReaderRequired, "json corpus reader is required")
	ErrFileOrDirRequired        = NewUserInput(CodeFileOrDirRequired, "-file or -dir is required")
	ErrDatabaseURLRequired      = NewUserInput(CodeDatabaseURLRequired, "DATABASE_URL is required")
	ErrTelegramTokenRequired    = NewUserInput(CodeTelegramTokenRequired, "TELEGRAM_BOT_TOKEN is required")
	ErrOpenAIAPIKeyRequired     = NewUserInput(CodeOpenAIAPIKeyRequired, "OPENAI_API_KEY is required")
)
