package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/workspace"
	"github.com/imuxin/mygo-quietui/workspace/settings"
)

// Export uses the same root, command palette, themes and scenes as the desktop window.
func exportGallery(dir string) error {
	for _, name := range []string{"light", "dark"} {
		out := filepath.Join(dir, name)
		if err := os.MkdirAll(out, 0755); err != nil {
			return err
		}
		g := newGallery()
		tt := galleryTester(g, windowWidth, windowHeight)
		defer tt.Close()
		if name == "dark" {
			if err := tt.Click("设置"); err != nil {
				return err
			}
			if err := tt.Click("深色"); err != nil {
				return err
			}
			if g.look != lookDark {
				return fmt.Errorf("display menu did not switch to dark")
			}
		}
		pages := []string{homeID}
		for _, p := range g.stories {
			pages = append(pages, p.ID)
		}
		for _, page := range settings.Pages() {
			pages = append(pages, "settings-"+string(page))
		}
		for _, id := range pages {
			if err := visitStory(tt, g, id); err != nil {
				return err
			}
			tt.MoveTo(mygo.Point{X: -1, Y: -1})
			tt.Advance(300 * time.Millisecond)
			tt.Frame()
			path := filepath.Join(out, id+".png")
			file, err := os.Create(path)
			if err != nil {
				return err
			}
			err = png.Encode(file, tt.Image())
			closeErr := file.Close()
			if err != nil {
				return fmt.Errorf("encode %s: %w", path, err)
			}
			if closeErr != nil {
				return closeErr
			}
		}
	}
	return nil
}

func galleryTester(g *gallery, w, h float32) *mygo.Tester {
	tt := mygo.NewTesterWith(g.view, w, h, mygo.TesterOptions{Now: time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)})
	tt.SetTitleBar(mygo.TitleBar{Left: 86, Height: workspace.HeaderHeight})
	return tt
}

func visitStory(tt *mygo.Tester, g *gallery, id string) error {
	if page, ok := strings.CutPrefix(id, "settings-"); ok {
		g.showSettings(settings.Page(page))
		tt.Frame()
		return nil
	}
	if g.currentPeek() == id {
		return nil
	}
	tt.Key(mygo.Cmd, mygo.KeyK)
	if !g.isSearchOpen() {
		return fmt.Errorf("command palette did not open on %s", g.currentPeek())
	}
	tt.Type(id)
	tt.Key(0, mygo.KeyEnter)
	if g.currentPeek() != id || g.isSearchOpen() {
		return fmt.Errorf("command palette selected %q for %q", g.currentPeek(), id)
	}
	return nil
}
