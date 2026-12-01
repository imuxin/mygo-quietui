// Package quietref reads the CSV samples produced by the adjacent Rust and GPUI harnesses.
package quietref

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

type Frame struct {
	t      *testing.T
	fields map[string]string
}

// Read resolves name relative to the package under test, so its fixtures travel with it.
func Read(t *testing.T, name string, count int) []Frame {
	t.Helper()
	path := filepath.Join("testdata", "quiet-reference", name+".csv")
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != count+1 {
		t.Fatalf("%s has %d samples, want %d", path, len(records)-1, count)
	}
	frames := make([]Frame, 0, count)
	for _, row := range records[1:] {
		f := Frame{t: t, fields: make(map[string]string, len(row))}
		for i, key := range records[0] {
			f.fields[key] = row[i]
		}
		frames = append(frames, f)
	}
	return frames
}

func (f Frame) Text(key string) string {
	f.t.Helper()
	v, ok := f.fields[key]
	if !ok {
		f.t.Fatalf("missing reference column %q", key)
	}
	return v
}

func (f Frame) Number(key string) float32 {
	f.t.Helper()
	value, err := strconv.ParseFloat(f.Text(key), 32)
	if err != nil {
		f.t.Fatalf("invalid reference column %q: %v", key, err)
	}
	return float32(value)
}
