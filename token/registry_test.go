package token

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRegistryConcurrentPublication(t *testing.T) {
	var registry Registry
	if _, ok := registry.Get("absent"); ok || len(registry.List()) != 0 {
		t.Fatal("zero registry must be empty")
	}
	if err := registry.Register(nil); err == nil {
		t.Fatal("nil theme registered")
	}
	if err := registry.Register(&Theme{ID: " "}); err == nil {
		t.Fatal("blank ID registered")
	}
	base := &Theme{ID: "light", Group: "pair", Mode: Light}
	registry.MustRegister(base)
	var writes atomic.Int32
	var group sync.WaitGroup
	for i := range 32 {
		group.Go(func() {
			v := &Theme{ID: fmt.Sprint(i), Group: "pair", Mode: Dark}
			if registry.Register(v) == nil {
				writes.Add(1)
			}
			if err := registry.Register(base); err == nil {
				t.Error("duplicate ID registered")
			}
			if got, ok := registry.ByGroupMode("pair", Light); !ok || got != base {
				t.Error("partially published theme")
			}
			list := registry.List()
			list[0] = nil
		})
	}
	group.Wait()
	variants := registry.List()
	if writes.Load() != 1 || len(variants) != 2 || variants[0] != base {
		t.Fatalf("registration order or snapshot isolation lost: %v", variants)
	}
	if dark, ok := registry.ByGroupMode("pair", Dark); !ok || dark != variants[1] {
		t.Fatal("inconsistent group index")
	}
	registry.MustRegister(&Theme{ID: "loose-1", Mode: Light})
	registry.MustRegister(&Theme{ID: "loose-2", Mode: Light})
}
