package i18n

import (
	"embed"
	"fmt"

	yaml "go.yaml.in/yaml/v3"
)

//go:embed *.yaml
var translations embed.FS

var messages map[string]string

var supported = map[string]string{
	"en": "en.yaml",
	"ru": "ru.yaml",
}

func Load(lang string) error {
	file, ok := supported[lang]
	if !ok {
		lang = "en"
		file = supported[lang]
	}

	data, err := translations.ReadFile(file)
	if err != nil {
		return fmt.Errorf("cannot read translations file: %w", err)
	}

	var m map[string]string
	if err := yaml.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("cannot parse translations: %w", err)
	}

	messages = m

	return nil
}

func T(key string) string {
	if messages == nil {
		return key
	}

	if v, ok := messages[key]; ok {
		return v
	}

	return key
}
