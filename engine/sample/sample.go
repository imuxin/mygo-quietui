// Package sample contains small Quiet files shared by the two desktop galleries.
package sample

import (
	"embed"
	"github.com/imuxin/mygo-quietui/engine"
)

//go:generate sh -c "sqlite3 supplies.tmp < supplies.sql && mv supplies.tmp supplies.sqlite"
//go:embed notes.md field.xml route.excalidraw supplies.sqlite
var files embed.FS

func Load(name string) (*engine.File, error) {
	b, err := files.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return engine.Decode(name, b)
}
