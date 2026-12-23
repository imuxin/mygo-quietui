// Gallery is the native, in-memory QuietUI component and motion library.
package main

import (
	"log"
	"os"
	"strings"
	"time"

	desktop "github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/workspace"
	"github.com/imuxin/mygo-quietui/workspace/settings"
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
	files := &nativeFiles{}
	g.files = files
	win := desktop.NewWindow(desktop.WindowOptions{
		Title: "Quiet UI · 组件库", Width: windowWidth, Height: windowHeight, MinWidth: 480, MinHeight: 400,
		TitleBarStyle: desktop.TitleBarHiddenInset, TitleBarHeight: workspace.HeaderHeight,
		TrafficLightPosition: &desktop.Point{X: 20, Y: workspace.HeaderHeight/2 - 7},
		Vibrancy:             desktop.VibrancyGlass, Content: mygo.View(g.view),
	})
	files.win = win
}

// nativeFiles runs the system's panels off the UI thread and returns to it
// through the window.
type nativeFiles struct{ win *desktop.Window }

func (f *nativeFiles) open(directory bool, extensions []string, then func([]string)) {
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

func (f *nativeFiles) save(name string, data []byte, then func(error)) {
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
	tabs            windowTabs
	prefs           *settings.State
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
	pinned          []string
	renamingRow     string
	renamingItem    folder.Item
	folderParent    string

	routeSig           *mygo.Signal[galleryRoute]
	lookSig            *mygo.Signal[appearance]
	craftCodeBlocksSig *mygo.Signal[bool]
	sideWidthSig       *mygo.Signal[float32]
	sideHiddenSig      *mygo.Signal[bool]
	compactNavSig      *mygo.Signal[bool]
	searchOpenSig      *mygo.Signal[bool]
	querySig           *mygo.Signal[string]
	matchSig           *mygo.Signal[int]
	newFolderSig       *mygo.Signal[bool]
	folderNameSig      *mygo.Signal[string]
	movingSig          *mygo.Signal[*folder.Item]
	moveToSig          *mygo.Signal[string]
	deletingSig        *mygo.Signal[*folder.Item]
	treeRevSig         *mygo.Signal[uint64]
	collectionRevSig   *mygo.Signal[uint64]
	noticesRevSig      *mygo.Signal[uint64]
}

func (g *gallery) isSearchOpen() bool {
	return g.searchOpenSig.Peek()
}

func (g *gallery) bumpTree() {
	g.treeRevSig.Set(g.treeRevSig.Peek() + 1)
}

func (g *gallery) bumpCollection() {
	g.collectionRevSig.Set(g.collectionRevSig.Peek() + 1)
}

func (g *gallery) bumpLibrary() {
	g.bumpTree()
	g.bumpCollection()
}

func (g *gallery) addNotice(msg string) {
	g.notices = append(g.notices, msg)
	g.noticesRevSig.Set(g.noticesRevSig.Peek() + 1)
}

func (g *gallery) setSideHidden(v bool) {
	g.sideHidden = v
	g.sideHiddenSig.Set(v)
}

func (g *gallery) setSideWidth(w float32) {
	g.sideWidth = w
	g.sideWidthSig.Set(w)
}

func (g *gallery) setCraftCodeBlocks(v bool) {
	g.craftCodeBlocks = v
	g.craftCodeBlocksSig.Set(v)
}

func (g *gallery) paletteFor(c *mygo.Context) *token.Theme {
	switch g.lookSig.Get() {
	case lookSystem:
		if c != nil && c.Theme().Dark {
			return preset.Dark()
		}
		return preset.Light()
	case lookDark:
		return preset.Dark()
	default:
		return preset.Light()
	}
}

func (g *gallery) appearance(which appearance) {
	g.look = which
	g.lookSig.Set(which)
	if g.setNativeLook != nil {
		g.setNativeLook(which)
	}
}

func (g *gallery) view() {
	c := mygo.Current()
	// Keep the window tracking system dark/light so explicit light/dark choices
	// do not discard OS or Tester.SetDark updates while overridden.
	theme.ApplyThemes(preset.Light(), preset.Dark())
	c.SetMenuPresentation(mygo.PopoverMenus)

	winSize := c.Size()
	vibrancy := c.Vibrancy()
	isCompact := mygo.NewMemo(func() bool { return winSize.Get().Width < sideMin+480 })
	showSide := mygo.NewMemo(func() bool { return !g.sideHiddenSig.Get() && !isCompact.Get() })
	palette := func() *token.Theme { return g.paletteFor(c) }

	mygo.Effect(func() {
		g.compact = isCompact.Get()
	})
	mygo.Effect(func() {
		g.noticesRevSig.Get()
		if len(g.notices) == 0 {
			return
		}
		for _, notice := range g.notices {
			c.Toast(notice)
		}
		g.notices = nil
	})
	mygo.Watch(g.compactNavSig.Get, func(open, _ bool) {
		if !open && g.renamingRow != "" {
			g.renamingRow, g.renamingItem = "", folder.Item{}
			g.bumpTree()
		}
	})

	mygo.Shortcut(mygo.Cmd, mygo.KeyO, func() { g.openFileDialog(c) })
	mygo.Shortcut(mygo.Cmd, mygo.KeySlash, func() { g.showSettings(settings.Shortcuts) })
	mygo.Shortcut(mygo.Cmd, mygo.KeyComma, func() {
		if g.currentPeek() != settingsID {
			g.open(settingsID)
		}
	})
	mygo.Shortcut(mygo.Cmd, mygo.KeyK, g.startSearch)
	mygo.Shortcut(mygo.Cmd, mygo.KeyJ, g.startSearch)
	mygo.Shortcut(mygo.Cmd, mygo.KeyBracketLeft, func() { g.travel(-1) })
	mygo.Shortcut(mygo.Cmd, mygo.KeyBracketRight, func() { g.travel(1) })
	library := &g.library
	mygo.Shortcut(mygo.Cmd, mygo.KeyN, func() { g.draftDocument(g.routePeek().folderID, false) })

	c.Root().Style(s.Background(func() s.Color {
		if !g.prefs.Opaque.Get() && vibrancy.Get() && !c.Preferences().ReduceTransparency {
			return s.Transparent
		}
		return theme.Color(palette().Colors.Sidebar)
	}))

	rootScope := theme.ScopedFunc(palette, func() {
		mygo.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
			mygo.Show(showSide, func() {
				theme.WithScope(palette, func() {
					side := mygo.Column().Key("navigation").Style(
						s.Width(func() s.Length { return s.Px(clampSide(g.sideWidthSig.Get(), winSize.Get().Width)) }),
						s.NoShrink(true),
						s.MinHeight(0),
					)
					if g.prefs.Motion.Peek() == 1 {
						side.Style(mygo.Animate(&mygo.Transition{Animation: mygo.Snappy, Width: true, Opacity: true}), s.Enter(s.Collapse(true), s.Opacity(0)), s.Exit(s.Collapse(true), s.Opacity(0)))
					}
					side.Children(func() {
						g.sideHeader()
						mygo.Show(func() bool { return g.current() == settingsID }, func() {
							theme.WithScope(palette, func() {
								g.prefs.Navigation()
								mygo.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.PaddingY(10), s.Gap(6)).Children(func() {

									g.lookControl(true)
								})
							})
						}, func() { theme.WithScope(palette, func() { g.navigation(); g.sideFooter() }) })
					})
				})
			})
			pane := mygo.Column().Key("page").Style(
				s.Grow(1), s.MinWidth(0), s.MinHeight(0),
				s.Dynamic(func() s.Attr {
					t := palette()
					return s.Of(
						s.Background(theme.Color(t.Colors.Background)),
						theme.ShadowAttr(t.Shadows.Plane),
					)
				}),
			)
			pane.Children(func() {
				g.tabStrip()
				mygo.Dynamic(func() {
					theme.WithScope(palette, func() {
						g.header(library, showSide.Get(), isCompact.Get())
					})
				})
				g.contents(palette)
			})
		})

		mygo.Show(isCompact, func() {
			theme.WithScope(palette, func() {
				ui.Dialog(g.compactNavSig, "浏览组件库", ui.DialogProps{Width: 380, Body: func() {
					g.navigation().Style(s.Height(350), s.Shrink(1))
				}})
			})
		})
		mygo.Show(showSide, func() {
			theme.WithScope(palette, func() {
				g.sideResizer(winSize)
			})
		})
		g.search()
		g.folderDialog(library)
		g.moveDialog()
		g.deleteDialog()
		library.editDialog(g.openFolder, g.bumpLibrary)
	})
	rootScope.Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Transparent))
}

func (g *gallery) contents(palette func() *token.Theme) {
	c := mygo.Current()
	winSize := c.Size()
	isPair := mygo.NewMemo(func() bool { return g.lookSig.Get() == lookPair })
	pairVertical := mygo.NewMemo(func() bool { return isPair.Get() && winSize.Get().Width < 820 })
	row := mygo.Row().Style(
		s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Align(s.Stretch),
		s.Direction(func() s.Axis {
			if pairVertical.Get() {
				return s.Vertical
			}
			return s.Horizontal
		}),
	)
	row.Children(func() {
		mygo.Show(isPair, func() {
			g.scene(func() *token.Theme { return preset.Light() }, "浅色")
			g.scene(func() *token.Theme { return preset.Dark() }, "深色")
		}, func() {
			g.scene(palette, "")
		})
	})
}

// Each pane starts with its own appearance. Cache the code-block overlay by
// base theme so system changes and paired panes both use the right palette.
func (g *gallery) sceneTheme(base *token.Theme) *token.Theme {
	if g.craftCodeBlocksSig.Get() {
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

type pageMountKey struct {
	id       string
	folderID string
}

func (g *gallery) pageKey() pageMountKey {
	r := g.route()
	if r.pageID == homeID {
		return pageMountKey{id: r.pageID, folderID: r.folderID}
	}
	return pageMountKey{id: r.pageID}
}

func (g *gallery) scene(baseFn func() *token.Theme, label string) {
	sceneThemeFn := func() *token.Theme {
		return g.sceneTheme(baseFn())
	}
	var scopeSize mygo.Reader[mygo.Size]
	scope := theme.ScopedFunc(sceneThemeFn, nil)
	scope.Key("pane-"+label).Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip))
	scopeSize = scope.Size()
	scope.Children(func() {
		theme.WithScope(sceneThemeFn, func() {
			if label != "" {
				mygo.Text(label).Style(
					s.FontSize(12), s.Padding(6, 20),
					s.TextColor(func() s.Color { return theme.Color(sceneThemeFn().Colors.MutedForeground) }),
				)
			}
			mygo.DynamicOn(g.pageKey, func(k pageMountKey) {
				id := k.id
				theme.WithScope(sceneThemeFn, func() {
					if page, ok := g.byID[id]; ok && page.viewport {
						page.Draw()
						return
					}
					if id == settingsID {
						g.settings()
						return
					}
					ui.ScrollArea(nil, func() {
						switch id {
						case homeID:
							g.folderHome(k.folderID, scopeSize)
							return

						}
						page, ok := g.byID[id]
						if ok && page.Group == "文档" {
							page.Draw()
							return
						}
						if !ok && g.section(id) == nil {
							g.folderHome(k.folderID, scopeSize)
							return
						}
						body := mygo.Column().Key(id).Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Stretch), s.Gap(20), s.Padding(20, 24, 36))
						body.Children(func() {
							mygo.Text(func() string {
								g.treeRevSig.Get()
								return g.title(id)
							}).Style(s.FontSize(26), s.FontWeight(600), s.FixedLineHeight(34)).Role(mygo.RoleHeading).Level(1)
							if group := g.section(id); group != nil {
								g.sectionIndex(group)
								return
							}
							page.Draw()
						})
					}, ui.ScrollAreaProps{AriaLabel: "当前页面"}).Key("scroll-"+id).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
				})
			})
		})
	})
}
