// Gallery is the native, in-memory QuietUI component and motion library.
package main

import (
	"log"
	"os"

	desktop "github.com/egoist/mygo"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/workspace"
)

const (
	homeID       = "library"
	windowWidth  = 1160
	windowHeight = 780
	sideWidth    = 268
)

func main() {
	if dir := os.Getenv("GALLERY_SNAPSHOT_DIR"); dir != "" {
		if err := exportGallery(dir); err != nil {
			log.Fatal(err)
		}
		return
	}
	desktop.App.WhenReady(func() {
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
		desktop.NewWindow(desktop.WindowOptions{
			Title: "Quiet UI · 组件库", Width: windowWidth, Height: windowHeight, MinWidth: 480, MinHeight: 400,
			TitleBarStyle: desktop.TitleBarHiddenInset, TitleBarHeight: workspace.HeaderHeight,
			TrafficLightPosition: &desktop.Point{X: 20, Y: workspace.HeaderHeight/2 - 7},
			Vibrancy:             desktop.VibrancyGlass, Content: mygo.View(g.view),
		})
	})
	if err := desktop.App.Run(); err != nil {
		log.Fatal(err)
	}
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
	sideHidden      bool
	compactNav      bool
	searchOpen      bool
	query           string
	match           int
	pinned          []string
	newFolder       bool
	folderName      string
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
	compact := width < sideWidth+480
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
		g.draftDocument(library)
	}
	base := theme.Color(t.Colors.Sidebar)
	if c.Vibrancy() && !c.Preferences().ReduceTransparency {
		base = mygo.Transparent
	}
	c.Root().Background(base)
	mygo.Row(c).Fill().AlignItems(mygo.Stretch).Children(func() {
		if showSide {
			side := mygo.Column(c.Key("navigation")).Width(sideWidth).Shrink(0).MinHeight(0)
			side.Children(func() {
				g.sideHeader(c)
				g.navigation(c)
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
	}
	g.search(c)
	g.folderDialog(c, library)
	library.editDialog(c, g.openFolder)
}

func (g *gallery) sideHeader(c *mygo.Context) {
	t := theme.Current(c)
	mygo.Row(c).Height(workspace.HeaderHeight).FillWidth().Shrink(0).Padding(0, 18, 0, max(18, c.TitleBar().Left+6)).
		AlignItems(mygo.Center).DragWindow().Children(func() {
		mygo.Text(c, "Quiet UI").FontSize(14).FontWeight(600).Top(-.5).SingleLine().TextColor(theme.Color(t.Colors.Foreground))
		mygo.Box(c).Grow(1)
		b := ui.IconButton(c, "sidebar", "收起侧栏").Size(32, 32).AlignSelf(mygo.Center)
		ui.Tooltip(c, b, "收起侧栏")
		if b.Clicked() {
			g.sideHidden = true
		}
	})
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
			if id == homeID {
				g.folderHome(c)
				return
			}
			page := g.byID[id]
			if page.Group == "文档" {
				page.Draw(c)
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
