package plugin_lcwpm

import (
	"net/url"
	"strings"

	"v/setting"
)

type language string

const (
	english language = "en"
	chinese language = "zh"
)

func (l language) text(en, zh string) string {
	if l == chinese {
		return zh
	}
	return en
}

type preferences struct {
	lang      language
	lastModel string
}

func loadPreferences() (preferences, error) {
	prefs := preferences{lang: english}
	config, err := setting.Read()
	if err != nil {
		return prefs, err
	}
	if config.String("lcwpm.language") == string(chinese) {
		prefs.lang = chinese
	}
	last := config.String("lcwpm.last_model")
	if decoded, err := url.QueryUnescape(last); err == nil {
		prefs.lastModel = decoded
	}
	return prefs, nil
}

func saveLanguage(lang language) error {
	return setting.Update("language", string(lang), "lcwpm")
}

func saveLastModel(id modelID) error {
	value := strings.ReplaceAll(url.QueryEscape(id.String()), "%2F", "/")
	return setting.Update("last_model", value, "lcwpm")
}
