package viper_test

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func deepNestedDoc(depth int) string {
	return strings.Repeat("{a: ", depth) + "1" + strings.Repeat("}", depth)
}

func deepKey(depth int) string {
	return strings.Repeat("a.", depth-1) + "a"
}

func readDeep(t *testing.T, depth int) *viper.Viper {
	t.Helper()
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader([]byte(deepNestedDoc(depth)))); err != nil {
		t.Fatalf("reading config: %v", err)
	}
	return v
}

func TestDeepNestedConfig(t *testing.T) {
	const depth = 256
	v := readDeep(t, depth)
	key := deepKey(depth)

	if got := v.Get(key); got != 1 {
		t.Fatalf("Get(%q) = %v, want 1", key, got)
	}
	if !v.IsSet(key) {
		t.Fatalf("IsSet(%q) = false", key)
	}
	if !v.InConfig(key) {
		t.Fatalf("InConfig(%q) = false", key)
	}

	settings := v.AllSettings()
	inner, ok := settings["a"].(map[string]any)
	if !ok {
		t.Fatalf("AllSettings()[\"a\"] is not a map")
	}
	for i := 1; i < depth-1; i++ {
		next, ok := inner["a"].(map[string]any)
		if !ok {
			t.Fatalf("missing nesting level %d", i)
		}
		inner = next
	}
	if inner["a"] != 1 {
		t.Fatalf("innermost value = %v, want 1", inner["a"])
	}
}

func TestFlatDottedKey(t *testing.T) {
	const depth = 512
	v := viper.New()
	v.SetConfigType("env")
	doc := deepKey(depth) + "=1"
	if err := v.ReadConfig(strings.NewReader(doc)); err != nil {
		t.Fatalf("reading config: %v", err)
	}
	key := deepKey(depth)
	if got := v.Get(key); got != "1" {
		t.Fatalf("Get(%q) = %v, want \"1\"", key, got)
	}
	if !v.InConfig(key) {
		t.Fatalf("InConfig(%q) = false", key)
	}
}

func TestAllSettingsAllocations(t *testing.T) {
	const small, large = 128, 512

	totalAlloc := func(depth int) uint64 {
		v := readDeep(t, depth)
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		_ = v.AllSettings()
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}

	smallAlloc := totalAlloc(small)
	largeAlloc := totalAlloc(large)
	t.Logf("depth %d = %d B, depth %d = %d B", small, smallAlloc, large, largeAlloc)

	// AllSettings used to allocate ~8x more memory each time the depth
	// doubled, because the joined key path was rebuilt for every candidate
	// prefix. Building the result map is linear in depth, so bound the
	// growth with a generous constant factor.
	if largeAlloc > 20*smallAlloc {
		t.Fatalf("AllSettings allocations grow too fast: depth %d = %d B, depth %d = %d B", small, smallAlloc, large, largeAlloc)
	}
}
