package engine

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/document"
)

const (
	progressiveThreshold = 4 << 20
	firstSection         = 256 << 10
)

// OpenProgressive is Open for a reader. For large independent Markdown
// sections it delivers a usable prefix immediately. Mount File.View to load
// the rest, or call Finish before consuming the page outside a view. Open
// and Decode retain their complete-snapshot contracts.
func OpenProgressive(path string, options ...Options) (*File, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".mdown", ".mdx":
	default:
		return Open(path, options...)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var opt Options
	if len(options) > 0 {
		opt = options[0]
	}
	dir := ""
	if opt.ReadAsset == nil {
		dir, err = filepath.Abs(filepath.Dir(path))
		if err != nil {
			return nil, err
		}
	}
	return progressive(path, data, opt, dir)
}

// ProgressiveMarkdown reads an in-memory Markdown snapshot. The asset
// resolver, if supplied, must remain usable from the parsing worker.
func ProgressiveMarkdown(name, source string, opt Options) (*File, error) {
	return progressive(name, []byte(source), opt, "")
}

type sections struct {
	source  []byte
	ends    []int
	next    int
	options Options
	dir     string
	mounts  int
	cancel  context.CancelFunc
	epoch   uint64
}

func progressive(name string, data []byte, opt Options, dir string) (*File, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%s: invalid UTF-8", name)
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	s := &sections{source: data, ends: sectionEnds(data), options: opt, dir: dir}
	page, err := s.parse(0)
	if err != nil {
		return nil, err
	}
	title := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	if title != "" && name != "" {
		page.Title = document.Plain(title)
	}
	f := &File{Name: title, Kind: Markdown, Page: page}
	if len(s.ends) > 1 {
		s.next = 1
		f.rest = s
	}
	return f, nil
}

// Scan line boundaries without allocating per line. A reference anywhere
// can change the interpretation of earlier text, so never split such files.
// Only unindented ATX headings after a blank line are safe cut points.
// Increase later batches geometrically to bound repeated outline work.
func sectionEnds(data []byte) []int {
	if len(data) < progressiveThreshold {
		return []int{len(data)}
	}
	var ends []int
	var fence byte
	var fenceLen int
	var mathBlock, htmlBlock, closed bool
	blank := true
	front := bytes.HasPrefix(data, []byte("---\n")) || bytes.HasPrefix(data, []byte("---\r\n"))
	threshold, batch := firstSection, firstSection
	for pos := 0; pos < len(data); {
		start := pos
		end := bytes.IndexByte(data[pos:], '\n')
		if end < 0 {
			pos = len(data)
		} else {
			pos += end + 1
		}
		line := bytes.TrimRight(data[start:pos], "\n\r")
		trim := bytes.TrimLeft(line, " ")
		if len(line)-len(trim) <= 3 && len(trim) > 0 && trim[0] == '[' && bytes.Contains(trim, []byte("]:")) {
			return []int{len(data)}
		}
		if front {
			if start != 0 && bytes.Equal(line, []byte("---")) {
				front = false
				blank = true
			}
			continue
		}
		if fence != 0 {
			n := leading(trim, fence)
			if n >= fenceLen && len(bytes.TrimSpace(trim[n:])) == 0 {
				fence = 0
			}
			blank = false
			continue
		}
		if bytes.HasPrefix(trim, []byte("$$")) {
			if len(trim) == 2 || !bytes.HasSuffix(bytes.TrimSpace(trim), []byte("$$")) {
				mathBlock = !mathBlock
			}
			blank = false
			continue
		}
		if mathBlock {
			continue
		}
		if len(trim) == 0 {
			blank = true
			if closed {
				htmlBlock = false
				closed = false
			}
			continue
		}
		if blank && !htmlBlock && trim[0] == '<' {
			htmlBlock = true
		}
		if htmlBlock {
			if bytes.HasPrefix(trim, []byte("</")) || bytes.Contains(trim, []byte("/>")) || bytes.Contains(trim, []byte("-->")) {
				closed = true
			}
			blank = false
			continue
		}
		if trim[0] == '`' || trim[0] == '~' {
			if n := leading(trim, trim[0]); n >= 3 {
				fence, fenceLen = trim[0], n
				blank = false
				continue
			}
		}
		if blank && start >= threshold && line[0] == '#' {
			n := leading(line, '#')
			if n <= 6 && n < len(line) && line[n] == ' ' {
				ends = append(ends, start)
				batch = min(batch*2, 4<<20)
				threshold = start + batch
			}
		}
		blank = false
	}
	return append(ends, len(data))
}
func leading(line []byte, ch byte) int {
	i := 0
	for i < len(line) && line[i] == ch {
		i++
	}
	return i
}

func (s *sections) parse(i int) (*document.Page, error) {
	start := 0
	if i > 0 {
		start = s.ends[i-1]
	}
	opt := s.options
	if s.dir != "" {
		root, err := os.OpenRoot(s.dir)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		opt.ReadAsset = root.ReadFile
	}
	return ParseMarkdown(string(s.source[start:s.ends[i]]), opt), nil
}

// Complete reports whether all sections have been published on this file.
func (f *File) Complete() bool { return f.rest == nil || f.rest.next == len(f.rest.ends) }

// Finish synchronously resolves an unmounted snapshot. Call on the owner
// thread before handing a complete document to an exporter.
func (f *File) Finish(ctx context.Context) error {
	if f.Complete() {
		return nil
	}
	s := f.rest
	if s.mounts != 0 {
		return errors.New("Markdown reader is mounted")
	}
	for s.next < len(s.ends) {
		if err := ctx.Err(); err != nil {
			return err
		}
		part, err := s.parse(s.next)
		if err != nil {
			return err
		}
		f.Page.Append(part.Blocks...)
		s.next++
	}
	s.source = nil
	return nil
}

// A pair of light/dark readers shares a loader. Each parse is acknowledged
// on the UI thread before the next starts. Unmounting the last reader cancels
// the worker, and an obsolete callback cannot append twice after a remount.
func (f *File) mountSections() {
	if f.Complete() {
		return
	}
	s := f.rest
	s.mounts++
	mygo.OnCleanup(func() {
		s.mounts--
		if s.mounts == 0 && s.cancel != nil {
			s.cancel()
			s.cancel = nil
			s.epoch++
		}
	})
	if s.cancel != nil {
		return
	}
	c := mygo.Current()
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	epoch, start := s.epoch, s.next
	// The captured input is immutable, even if a newer worker finishes first.
	input := sections{source: s.source, ends: s.ends, options: s.options, dir: s.dir}
	go func() {
		for i := start; i < len(input.ends) && ctx.Err() == nil; i++ {
			part, err := input.parse(i)
			if ctx.Err() != nil {
				return
			}
			done := make(chan struct{})
			c.Post(func() {
				defer close(done)
				if epoch != s.epoch || ctx.Err() != nil {
					return
				}
				if err != nil {
					c.Toast(err.Error())
					cancel()
					s.cancel = nil
					return
				}
				f.Page.Append(part.Blocks...)
				s.next = i + 1
				if s.next == len(s.ends) {
					s.source = nil
					cancel()
					s.cancel = nil
				}
			})
			select {
			case <-ctx.Done():
				return
			case <-done:
			}
		}
	}()
}
