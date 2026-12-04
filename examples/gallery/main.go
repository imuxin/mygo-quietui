// Gallery is the native, in-memory QuietUI component and motion library.
package main

import (
	"log"
	"os"
	"strings"
	"time"

	desktop "github.com/egoist/mygo"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/workspace"
)

const (
	homeID       = "library"
	settingsID   = "settings"
	windowWidth  = 1160
	windowHeight = 780
)

func main() {
	if dir := os.Getenv("GALLERY_SNAPSHOT_DIR"); dir != "" {
		if err := exportGallery(dir); err != nil {
			log.Fatal(err)
		}
		return
	}
	desktop.App.WhenReady(func() { openWindow("") })
	if err := desktop.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// openWindow opens a gallery window with its own sample data, showing the
// sidebar row when that data has it.
func openWindow(row string) {
	g := newGallery()
	g.setNativeLook = func(look appearance) {
		mode := desktop.ThemeLight
		switch look {
		case lookSystem:
			mode = desktop.ThemeSystem
		case lookDark:
			mode = desktop.ThemeDark
		}
		desktop.Theme.SetSource(mode)
	}
	g.openWindow = openWindow
	if _, ok := g.rowEntry(row); ok {
		g.openRow(row, time.Now())
	}
	win := desktop.NewWindow(desktop.WindowOptions{
		Title: "Quiet UI · 组件库", Width: windowWidth, Height: windowHeight, MinWidth: 480, MinHeight: 400,
		TitleBarStyle: desktop.TitleBarHiddenInset, TitleBarHeight: workspace.HeaderHeight,
		TrafficLightPosition: &desktop.Point{X: 20, Y: workspace.HeaderHeight/2 - 7},
		Vibrancy:             desktop.VibrancyGlass, Content: mygo.View(g.view),
	})
	g.files = nativeFiles{win}
}

// nativeFiles runs the system's panels off the UI thread and returns to it
// through the window.
type nativeFiles struct{ win *desktop.Window }

func (f nativeFiles) open(directory bool, extensions []string, then func([]string)) {
	opts := desktop.OpenDialogOptions{Parent: f.win, Directory: directory, Multiple: !directory}
	if len(extensions) > 0 {
		opts.Filters = []desktop.FileFilter{{Name: strings.ToUpper(extensions[0]), Extensions: extensions}}
	}
	go func() {
		paths, err := desktop.Dialog.Open(opts)
		if err != nil || len(paths) == 0 {
			if err != nil {
				log.Print(err)
			}
			return
		}
		f.win.Update(func() { then(paths) })
	}()
}

func (f nativeFiles) save(name string, data []byte, then func(error)) {
	go func() {
		path, err := desktop.Dialog.Save(desktop.SaveDialogOptions{Parent: f.win, DefaultPath: name})
		if err == nil && path == "" {
			return
		}
		if err == nil {
			err = os.WriteFile(path, data, 0o644)
		}
		f.win.Update(func() { then(err) })
	}()
}

type appearance uint8

const (
	lookSystem appearance = iota
	lookLight
	lookDark
	lookPair
)

type gallery struct {
	library         folderWorkspace
	stories         []story
	byID            map[string]story
	groups          []section
	expanded        map[string]bool
	history         []galleryRoute
	position        int
	look            appearance
	craftCodeBlocks bool
	feishuThemes    map[*token.Theme]*token.Theme
	setNativeLook   func(appearance)
	openWindow      func(row string)
	files           fileAccess
	notices         []string
	sideWidth       float32
	sideHidden      bool
	compact         bool
	compactNav      bool
	searchOpen      bool
	query           string
	match           int
	pinned          []string
	renamingRow     string
	renamingItem    folder.Item
	newFolder       bool
	folderName      string
	folderParent    string
	moving          *folder.Item
	moveTo          string
	deleting        *folder.Item
}

func (g *gallery) palette(c *mygo.Context) *token.Theme {
	switch g.look {
	case lookSystem:
		return theme.Current(c)
	case lookDark:
		return preset.Dark()
	default:
		return preset.Light()
	}
}

func (g *gallery) appearance(which appearance) {
	g.look = which
	if g.setNativeLook != nil {
		g.setNativeLook(which)
	}
}

func (g *gallery) view(c *mygo.Context) {
	t := g.palette(c)
	theme.Apply(c, t)
	c.SetMenuPresentation(mygo.PopoverMenus)
	width, _ := c.Size()
	compact := width < sideMin+480
	g.compact = compact
	showSide := !g.sideHidden && !compact
	if c.Shortcut(mygo.Cmd, mygo.KeyK) || c.Shortcut(mygo.Cmd, mygo.KeyJ) {
		g.startSearch()
	}
	if c.Shortcut(mygo.Cmd, mygo.KeyBracketLeft) {
		g.travel(-1)
	}
	if c.Shortcut(mygo.Cmd, mygo.KeyBracketRight) {
		g.travel(1)
	}
	library := &g.library
	if c.Shortcut(mygo.Cmd, mygo.KeyN) {
		g.draftDocument(g.route().folderID, false)
	}
	for _, notice := range g.notices {
		c.Toast(notice)
	}
	g.notices = nil
	base := theme.Color(t.Colors.Sidebar)
	if c.Vibrancy() && !c.Preferences().ReduceTransparency {
		base = mygo.Transparent
	}
	c.Root().Background(base)
	mygo.Row(c).Fill().AlignItems(mygo.Stretch).Children(func() {
		if showSide {
			g.sideWidth = clampSide(g.sideWidth, width)
			side := mygo.Column(c.Key("navigation")).Width(g.sideWidth).Shrink(0).MinHeight(0)
			side.Children(func() {
				g.sideHeader(c)
				g.navigation(c)
				g.sideFooter(c)
			})
		}
		pane := mygo.Column(c.Key("page")).Grow(1).MinWidth(0).MinHeight(0).Background(theme.Color(t.Colors.Background))
		theme.ApplyShadow(pane, t.Shadows.Plane)
		pane.Children(func() {
			g.header(c, library, showSide, compact)
			g.contents(c)
		})
	})
	if compact && g.compactNav {
		ui.Dialog(c, &g.compactNav, "浏览组件库", ui.DialogProps{Width: 380, Body: func() {
			g.navigation(c).Height(350).Shrink(1)
		}})
		if !g.compactNav {
			g.renamingRow = ""
		}
	}
	if showSide {
		g.sideResizer(c, width)
	}
	g.search(c)
	g.folderDialog(c, library)
	g.moveDialog(c)
	g.deleteDialog(c)
	library.editDialog(c, g.openFolder)
}

func (g *gallery) contents(c *mygo.Context) {
	row := mygo.Row(c).Grow(1).MinHeight(0).FillWidth().AlignItems(mygo.Stretch)
	w, _ := c.Size()
	if g.look == lookPair && w < 820 {
		row.Column()
	}
	row.Children(func() {
		if g.look == lookPair {
			g.scene(c, preset.Light(), "浅色")
			g.scene(c, preset.Dark(), "深色")
		} else {
			g.scene(c, theme.Current(c), "")
		}
	})
}

// Each pane starts with its own appearance. Cache the code-block overlay by
// base theme so system changes and paired panes both use the right palette.
func (g *gallery) sceneTheme(base *token.Theme) *token.Theme {
	if g.craftCodeBlocks {
		return base
	}
	if t := g.feishuThemes[base]; t != nil {
		return t
	}
	if g.feishuThemes == nil {
		g.feishuThemes = make(map[*token.Theme]*token.Theme)
	}
	t := preset.WithFeishuCodeBlocks(base)
	g.feishuThemes[base] = t
	return t
}

func (g *gallery) scene(c *mygo.Context, t *token.Theme, label string) {
	id := g.current()
	t = g.sceneTheme(t)
	scope := theme.Scoped(c.Key("pane-"+label), t).Grow(1).Basis(0).MinHeight(0).MinWidth(0).Clip()
	scope.Children(func() {
		if label != "" {
			mygo.Text(c, label).FontSize(12).Padding(6, 20).TextColor(theme.Color(t.Colors.MutedForeground))
		}
		ui.ScrollArea(c.Key("scroll-"+id), nil, func() {
			switch id {
			case homeID:
				g.folderHome(c)
				return
			case settingsID:
				g.settings(c)
				return
			}
			page, ok := g.byID[id]
			if ok && page.Group == "文档" {
				page.Draw(c)
				return
			}
			if !ok && g.section(id) == nil {
				g.folderHome(c)
				return
			}
			body := mygo.Column(c.Key(id)).FillWidth().MinWidth(0).AlignItems(mygo.Stretch).Padding(20, 24, 36).Gap(20)
			body.Children(func() {
				mygo.Text(c, g.title(id)).FontSize(26).FontWeight(600).FixedLineHeight(34).Role(mygo.RoleHeading).Level(1)
				if group := g.section(id); group != nil {
					g.sectionIndex(c, group)
					return
				}
				page.Draw(c)
			})
		}, ui.ScrollAreaProps{AriaLabel: "当前页面"}).FillWidth().Grow(1).MinHeight(0)
	})
}
