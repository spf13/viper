package viper_test

import (
	"bytes"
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
	const small, large = 128, 1024

	avgAllocs := func(depth int) float64 {
		v := readDeep(t, depth)
		return testing.AllocsPerRun(10, func() {
			_ = v.AllSettings()
		})
	}

	smallAllocs := avgAllocs(small)
	largeAllocs := avgAllocs(large)
	t.Logf("depth %d = %g allocs, depth %d = %g allocs", small, smallAllocs, large, largeAllocs)

	// AllSettings used to rebuild the joined key path for every candidate
	// prefix, which made its allocation count grow quadratically with the
	// nesting depth. Building the result map is linear in depth, so bound
	// the growth with a generous constant factor.
	if largeAllocs > 20*smallAllocs {
		t.Fatalf("AllSettings allocations grow too fast: depth %d = %g allocs, depth %d = %g allocs", small, smallAllocs, large, largeAllocs)
	}
}

// A key that starts or ends with the delimiter, or that has two in a row,
// splits into empty path elements. Such keys resolve to nothing.
func TestKeysWithEmptyPathElements(t *testing.T) {
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader("a: 1\nb:\n  c: 2\n")); err != nil {
		t.Fatalf("reading config: %v", err)
	}

	if got := v.Get("a"); got != 1 {
		t.Fatalf("Get(%q) = %v, want 1", "a", got)
	}
	if got := v.Get("b.c"); got != 2 {
		t.Fatalf("Get(%q) = %v, want 2", "b.c", got)
	}

	for _, key := range []string{".", "a.", ".a", "a..b", "..b.c", "b.c.", "b..c"} {
		if got := v.Get(key); got != nil {
			t.Errorf("Get(%q) = %v, want nil", key, got)
		}
		if v.InConfig(key) {
			t.Errorf("InConfig(%q) = true, want false", key)
		}
		if v.IsSet(key) {
			t.Errorf("IsSet(%q) = true, want false", key)
		}
	}
}

// Candidate prefix keys are sliced from the original key with per-element
// offsets, so a delimiter longer than one byte must survive every search
// frame, including after the search backtracks to a shorter prefix.
func TestMultiCharacterDelimiter(t *testing.T) {
	v := viper.NewWithOptions(viper.KeyDelimiter("::"))
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader("a:\n b::c: 1\n")); err != nil {
		t.Fatalf("reading config: %v", err)
	}

	if got := v.Get("a::b::c"); got != 1 {
		t.Fatalf("Get(%q) = %v, want 1", "a::b::c", got)
	}
	if !v.InConfig("a::b::c") {
		t.Fatalf("InConfig(%q) = false", "a::b::c")
	}
	if !v.IsSet("a::b::c") {
		t.Fatalf("IsSet(%q) = false", "a::b::c")
	}
}
