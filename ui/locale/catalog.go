// Package locale provides Quiet UI messages without changing the host's languages.
package locale

import (
	"embed"
	"strings"
	"sync"

	"github.com/egoist/mygo/i18n"
)

//go:embed *.json
var files embed.FS

// Catalog allows host applications to override messages under quietui.<key>.
var Catalog = func() library {
	catalog, err := i18n.NewLibraryCatalog(files, "en", "quietui")
	if err != nil {
		panic(err)
	}
	return library{catalog}
}()

// Text resolves static keys held by command and option tables. User titles,
// file names and document text are never passed through this lookup.
func Text(key string) string {
	if key == "" {
		return ""
	}
	return Catalog.Say(key, nil)
}

// Standalone Quiet views retain their original Chinese UI. A multilingual
// host registers its catalog before mounting the first view.
type library struct{ *i18n.Catalog }

var hasHost = sync.OnceValue(func() bool { return len(i18n.Languages()) > 0 })

func (c library) Say(key string, args map[string]any) string {
	if !hasHost() {
		return c.Format("zh-Hans", key, args)
	}
	return c.Catalog.Say(key, args)
}

// Matches searches the built-in source and translated labels, including
// when the host displays an override.
func Matches(key, query string) bool {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return true
	}
	for _, lang := range []string{"en", "zh-Hans"} {
		if strings.Contains(strings.ToLower(Catalog.Format(lang, key, nil)), query) {
			return true
		}
	}
	return false
}

// Bilingual selects metadata bundled with the emoji index.
func Bilingual(english, chinese string) string {
	if !hasHost() || i18n.Base(i18n.Locale()) == "zh" {
		return chinese
	}
	return english
}
