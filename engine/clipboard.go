package engine

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"

	"github.com/egoist/mygo/transfer"
	d "github.com/imuxin/mygo-quietui/document"
)

// ClipboardBlocks reads a fragment, never importing the source title or
// loading assets named by untrusted clipboard markup.
func ClipboardBlocks(data transfer.Data, plain string) d.Blocks {
	meta, err := data.Read("zed-metadata")
	if err == nil {
		sum, _ := data.Read("zed-text-hash")
		var xml string
		if len(sum) == 8 && binary.BigEndian.Uint64(sum) == quietTextHash(plain) && json.Unmarshal(meta, &xml) == nil {
			if p, err := readXML([]byte(xml), Options{}); err == nil && len(p.Blocks) > 0 {
				return p.Blocks
			}
		}
	}
	if raw, err := data.Read(transfer.HTML); err == nil {
		if p, err := readHTML(raw, Options{}); err == nil && len(p.Blocks) > 0 {
			if len(p.Blocks) != 1 || p.Blocks[0].Text.String() != strings.TrimSpace(plain) || len(p.Blocks[0].Text) != 1 || p.Blocks[0].Text[0].Marks != (d.Marks{}) {
				return p.Blocks
			}
		}
	}
	if raw, err := data.Read(transfer.Markdown); err == nil && len(raw) > 0 {
		plain = string(raw)
	}
	if strings.TrimSpace(plain) == "" {
		return nil
	}
	return ParseMarkdown(plain).Blocks
}

// GPUI's ClipboardString::text_hash is SeaHash over Rust's Hash for str
// (including its 0xff terminator). The pasteboard stores the result big endian.
func quietTextHash(text string) uint64 {
	const multiplier uint64 = 0x6eed0e9da4d94a4f
	mix := func(x uint64) uint64 { x *= multiplier; return (x ^ (x>>32)>>(x>>60)) * multiplier }
	state := [4]uint64{0x16f11fe89b0d677c, 0xb480a793d8e6c86c, 0x6fe2e5aaf078ebc9, 0x14f994a4c5259381}
	data := append([]byte(text), 0xff)
	size := uint64(len(data))
	for i := 0; len(data) > 0; i = (i + 1) % 4 {
		var word [8]byte
		n := copy(word[:], data)
		state[i] = mix(state[i] ^ binary.LittleEndian.Uint64(word[:]))
		data = data[n:]
	}
	return mix(state[0] ^ state[1] ^ state[2] ^ state[3] ^ size)
}

// FragmentData advertises the host's lossless payload together with open
// formats. Other applications can choose a representation they understand.
func FragmentData(format transfer.Format, raw []byte, markdown, plain string) transfer.Data {
	reps := []transfer.Representation{transfer.Bytes(format, raw), transfer.Bytes(transfer.Markdown, []byte(markdown)), transfer.Bytes(transfer.Text, []byte(plain))}
	var html bytes.Buffer
	if err := htmlClipboard.Convert([]byte(markdown), &html); err == nil {
		reps = append(reps, transfer.Bytes(transfer.HTML, html.Bytes()))
	}
	return transfer.New(transfer.NewItem(reps...))
}

var htmlClipboard = goldmark.New(goldmark.WithExtensions(extension.GFM))
