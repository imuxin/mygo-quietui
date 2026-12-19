package folder

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token/preset"
)

// GALLERY_SNAPSHOT_DIR=/tmp/gallery go test ./folder -run TestFolderSnapshots -count=1
// The PNGs retain straight 8-bit colors. The APNGs contain those same
// complete frames at 60 Hz, so stepping an exported movie is lossless.
func TestFolderSnapshots(t *testing.T) {
	out := os.Getenv("GALLERY_SNAPSHOT_DIR")
	if out == "" {
		t.Skip("set GALLERY_SNAPSHOT_DIR to export folder frames")
	}
	root := filepath.Join(out, "folder-motion")
	lib := testLibrary()
	var player Playback
	tt := studyTester(t, &player, &lib, preset.Light())
	keyframes := map[Sequence]map[int]string{Hover: {0: "rest", 20: "hover", 32: "press"}, Drop: {14: "grab", 35: "mouth", 54: "arrival", 60: "dip", 120: "filed"}, Return: {60: "return-home"}, Reentry: {43: "reentry"}}
	for _, seq := range []Sequence{Hover, Drop, Return, Reentry} {
		folder := filepath.Join(root, "frames", string(seq))
		if err := os.MkdirAll(folder, 0755); err != nil {
			t.Fatal(err)
		}
		var movie bytes.Buffer
		encoder := png.Encoder{CompressionLevel: png.BestSpeed}
		var serial uint32
		for frame := 0; frame <= LastFrame; frame++ {
			player.Seek(seq, frame)
			tt.Frame()
			var encoded bytes.Buffer
			if err := encoder.Encode(&encoded, tt.Image()); err != nil {
				t.Fatal(err)
			}
			data := encoded.Bytes()
			if err := os.WriteFile(filepath.Join(folder, fmt.Sprintf("%03d.png", frame)), data, 0644); err != nil {
				t.Fatal(err)
			}
			if name := keyframes[seq][frame]; name != "" {
				if err := os.WriteFile(filepath.Join(root, name+".png"), data, 0644); err != nil {
					t.Fatal(err)
				}
			}
			serial = appendPNGFrame(&movie, data, frame, serial)
		}
		chunk(&movie, "IEND", nil)
		// Verify the file with the native APNG player before publishing it.
		decoder, err := mygo.NewAPNGDecoder(movie.Bytes())
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i <= LastFrame; i++ {
			if _, err = decoder.Next(); err != nil {
				t.Fatalf("%s frame %d: %v", seq, i, err)
			}
		}
		if _, err = decoder.Next(); err != io.EOF {
			t.Fatalf("%s has extra frames: %v", seq, err)
		}
		if err = os.WriteFile(filepath.Join(root, string(seq)+".apng"), movie.Bytes(), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

// A desktop capture is opaque RGBA/RGB without a palette. Keep its IHDR
// and compressed IDAT payloads, adding APNG's frame control and sequence
// numbers. Each frame replaces the previous full image.
func appendPNGFrame(out *bytes.Buffer, data []byte, frame int, serial uint32) uint32 {
	be := binary.BigEndian
	if frame == 0 {
		out.Write(data[:8])
	}
	for rest := data[8:]; len(rest) >= 12; {
		n := int(be.Uint32(rest))
		kind := string(rest[4:8])
		payload := rest[8 : 8+n]
		switch kind {
		case "IHDR":
			if frame == 0 {
				out.Write(rest[:12+n])
				var control [8]byte
				be.PutUint32(control[:], LastFrame+1)
				chunk(out, "acTL", control[:])
			}
			var fc [26]byte
			be.PutUint32(fc[:], serial)
			serial++
			copy(fc[4:12], payload[:8])
			be.PutUint16(fc[20:], 1)
			be.PutUint16(fc[22:], 60)
			chunk(out, "fcTL", fc[:])
		case "IDAT":
			if frame == 0 {
				out.Write(rest[:12+n])
			} else {
				fd := make([]byte, 4+len(payload))
				be.PutUint32(fd, serial)
				serial++
				copy(fd[4:], payload)
				chunk(out, "fdAT", fd)
			}
		}
		rest = rest[12+n:]
	}
	return serial
}

func chunk(out *bytes.Buffer, kind string, data []byte) {
	var word [4]byte
	binary.BigEndian.PutUint32(word[:], uint32(len(data)))
	out.Write(word[:])
	out.WriteString(kind)
	out.Write(data)
	check := crc32.NewIEEE()
	check.Write([]byte(kind))
	check.Write(data)
	binary.BigEndian.PutUint32(word[:], check.Sum32())
	out.Write(word[:])
}
