package flags

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
)

const (
	addrHelpText = `
The address to listen.
Overrides the TELESANTA_ADDR environment variable if set.
Default = :8080
`
	dbHelpText = `
SQLite database file path.
Overrides the TELESANTA_DB environment variable if set.
Default = /var/lib/telegram-santa/database.sqlite
`
	webhookTokenHelpText = `
A secret token to be sent in a header
"X-Telegram-Bot-Api-Secret-Token" in every webhook request.
Overrides the TELESANTA_WEBHOOK_TOKEN environment variable if set.
Required.
`
	// #nosec G101
	botTokenHelpText = `
Telegram bot's unique authentication token.
Overrides the TELESANTA_BOT_TOKEN environment variable if set.
Required.
`
	langHelpText = `
Telegram bot's language.
Overrides the TELESANTA_LANG environment variable if set.
Default = en
`
)

var ErrRequiredFlagError = errors.New("flag required")

// Retrieves the value of the environment variable named by the `key`.
// It returns the value if variable present and value not empty.
// Otherwise it returns string value `def`.
func stringFromEnv(key string, def string) string {
	if v := os.Getenv(key); v != "" {
		return strings.TrimSpace(v)
	}

	return def
}

type Flags struct {
	Addr         string
	Database     string
	WebhookToken string
	BotToken     string
	Lang         string
	Verbose      bool
	Version      bool
}

func (f *Flags) Validate() error {
	if f.BotToken == "" {
		return fmt.Errorf("%w: bot token is required", ErrRequiredFlagError)
	}

	if f.WebhookToken == "" {
		return fmt.Errorf("%w: webhook token is required", ErrRequiredFlagError)
	}

	return nil
}

func Parse() Flags {
	flags := Flags{
		Addr:         stringFromEnv("TELESANTA_ADDR", ":8080"),
		Database:     stringFromEnv("TELESANTA_DB", "/var/lib/telegram-santa/database.sqlite"),
		WebhookToken: stringFromEnv("TELESANTA_WEBHOOK_TOKEN", ""),
		BotToken:     stringFromEnv("TELESANTA_BOT_TOKEN", ""),
		Lang:         stringFromEnv("TELESANTA_LANG", "en"),
	}

	flag.StringVar(&flags.Addr, "address", flags.Addr, strings.TrimSpace(addrHelpText))
	flag.StringVar(&flags.Database, "config", flags.Database, strings.TrimSpace(dbHelpText))
	flag.StringVar(&flags.WebhookToken, "webhook-token", flags.WebhookToken, strings.TrimSpace(webhookTokenHelpText))
	flag.StringVar(&flags.BotToken, "bot-token", flags.BotToken, strings.TrimSpace(botTokenHelpText))
	flag.StringVar(&flags.Lang, "lang", flags.Lang, strings.TrimSpace(langHelpText))
	flag.BoolVar(&flags.Verbose, "v", false, "Enables verbose mode")
	flag.BoolVar(&flags.Version, "version", false, "Shows version and exit")
	flag.Parse()

	return flags
}
