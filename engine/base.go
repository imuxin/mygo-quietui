package engine

import (
	"errors"
	"fmt"
	"strings"

	mygo "github.com/egoist/mygo/ui"
	db "github.com/imuxin/mygo-quietui/database"
	"gopkg.in/yaml.v3"
)

// Base views describe a folder. The host supplies its already indexed notes,
// so opening an untrusted view never triggers a scan outside the library.
func readBase(data []byte, opt Options) ([]*db.Table, error) {
	var config struct {
		Views []struct {
			Name, Type string
			Order      []string
			Sort       []struct{ Property, Direction string }
			Group      struct{ Property string } `yaml:"groupBy"`
		}
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}
	if len(config.Views) == 0 {
		return nil, errors.New("missing Obsidian Base views")
	}
	table := &db.Table{Name: "文件夹", Records: opt.BaseNotes}
	names := map[string]bool{}
	add := func(key string) string {
		key = strings.TrimPrefix(key, "note.")
		if key != "" && !names[key] {
			label := key
			if key == "file.name" {
				label = "标题"
			}
			table.Fields = append(table.Fields, db.Field{ID: key, Name: label, Kind: db.Text})
			names[key] = true
		}
		return key
	}
	add("file.name")
	for i, v := range config.Views {
		view := db.View{Name: v.Name}
		if view.Name == "" {
			view.Name = fmt.Sprintf("表格 %d", i+1)
		}
		for _, col := range v.Order {
			view.Order = append(view.Order, add(col))
		}
		for _, order := range v.Sort {
			view.Sorts = append(view.Sorts, mygo.SortOrder{Column: add(order.Property), Descending: strings.EqualFold(order.Direction, "DESC")})
		}
		view.Group = add(v.Group.Property)
		table.Views = append(table.Views, view)
	}
	return []*db.Table{table}, nil
}
