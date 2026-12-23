// Package engine reads Quiet files into native MyGo models. Decode and Open can
// run off the UI thread. After mounting a File, use it only on the UI thread.
package engine

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/database"
	"github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type Kind string

const (
	DocXML   Kind = "xml"
	Markdown Kind = "md"
	Database Kind = "sqlite"
	Board    Kind = "excalidraw"
	HTML     Kind = "html"
	Base     Kind = "base"
)

var ErrUnsupported = errors.New("unsupported Quiet file extension")

// File holds a Page, Tables or a Board according to Kind. Tables keep file order.
type File struct {
	rest   *sections
	Kind   Kind
	Name   string
	Page   *document.Page
	Tables []*database.Table
	Board  *board.State
	images map[string]*mygo.Bitmap
}

// Options controls asset loading. Decode never reads files unless ReadAsset is
// supplied. Open resolves relative assets beneath the file's directory.
type Options struct {
	BaseNotes []database.Record // Indexed notes for .base views, keyed by file.name and property name.
	ReadAsset func(string) ([]byte, error)
}

func Open(path string, options ...Options) (*File, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(options) > 0 && options[0].ReadAsset != nil {
		return Decode(path, raw, options...)
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	var opt Options
	if len(options) > 0 {
		opt = options[0]
	}
	opt.ReadAsset = root.ReadFile
	return Decode(path, raw, opt)
}

func Decode(name string, data []byte, options ...Options) (*File, error) {
	ext := filepath.Ext(name)
	f := &File{Name: strings.TrimSuffix(filepath.Base(name), ext)}
	var opt Options
	if len(options) > 0 {
		opt = options[0]
	}
	switch strings.ToLower(ext) {
	case ".md", ".markdown", ".mdown", ".mdx":
		f.Kind = Markdown
	case ".xml":
		f.Kind = DocXML
	case ".excalidraw":
		f.Kind = Board
	case ".sqlite":
		f.Kind = Database
	case ".htm", ".html":
		f.Kind = HTML
	case ".base":
		f.Kind = Base
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupported, ext)
	}
	if f.Kind != Database {
		data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
		if !utf8.Valid(data) {
			return nil, fmt.Errorf("%s: invalid UTF-8", name)
		}
	}
	var err error
	switch f.Kind {
	case Markdown:
		f.Page = ParseMarkdown(string(data), opt)
	case DocXML:
		f.Page, err = readXML(data, opt)
	case Board:
		f.Board, f.images, err = readBoard(data)
	case Database:
		f.Tables, err = readDatabase(data)
	case HTML:
		f.Page, err = readHTML(data, opt)
	case Base:
		f.Tables, err = readBase(data, opt)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if f.Page != nil && len(f.Page.Title) == 0 {
		f.Page.Title = document.Plain(f.Name)
	}
	return f, nil
}

// View takes the available space. Pages have an independent scroll position
// and outline per mount. Database and board edits stay in memory.
func (f *File) View(options ...document.ReaderOptions) mygo.Element {
	if f == nil || mygo.Current() == nil {
		return mygo.Element{}
	}
	if f.Page != nil {
		if f.rest != nil {
			var opt document.ReaderOptions
			if len(options) > 0 {
				opt = options[0]
			}
			opt.Virtualize = true
			f.mountSections()
			return f.Page.Reader(opt)
		}
		return f.Page.Reader(options...)
	}
	if f.Board != nil {
		return board.Canvas(f.Board, board.Props{Label: f.Name, Image: func(id string) *mygo.Bitmap { return f.images[id] }}).Style(s.Grow(1), s.Basis(0), s.MinHeight(0))
	}
	cur := theme.Bound()
	return mygo.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		if len(f.Tables) == 0 {
			mygo.Text(locale.NoTables())
			return
		}
		selected := mygo.NewSignal(f.Tables[0].Name)
		if len(f.Tables) > 1 {
			var names []string
			for _, table := range f.Tables {
				names = append(names, table.Name)
			}
			ui.Select(selected, names, ui.FieldProps{AriaLabel: locale.DataTables()}).Style(s.Width(200))
		}
		mygo.DynamicOn(selected.Get, func(name string) {
			theme.WithScope(cur, func() {
				for _, table := range f.Tables {
					if table.Name == name {
						database.Block(table, database.Props{Standalone: true}).Style(s.Grow(1), s.MinHeight(0), s.Basis(0))
						return
					}
				}
			})
		})
	})
}

func (o Options) asset(source string) []byte {
	if o.ReadAsset == nil || source == "" {
		return nil
	}
	uri, err := url.Parse(source)
	if err != nil || uri.IsAbs() || uri.Host != "" || !filepath.IsLocal(uri.Path) {
		return nil
	}
	b, _ := o.ReadAsset(filepath.FromSlash(uri.Path))
	return b
}
func (o Options) picture(source, alt, caption string) *document.Picture {
	pic := &document.Picture{Source: source, Alt: alt, Caption: caption}
	if b := o.asset(source); len(b) > 0 {
		pic.Bitmap, _ = mygo.DecodeBitmap(b)
	}
	return pic
}
