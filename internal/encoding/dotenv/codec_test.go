package dotenv

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// original form of the data.
const original = `# key-value pair
KEY=value
`

// encoded form of the data.
const encoded = `KEY=value
`

// data is Viper's internal representation.
var data = map[string]any{
	"KEY": "value",
}

func TestCodec_Encode(t *testing.T) {
	codec := Codec{}

	b, err := codec.Encode(data)
	require.NoError(t, err)

	assert.Equal(t, encoded, string(b))
}

func TestCodec_EncodeRoundTripSpecialCharacters(t *testing.T) {
	codec := Codec{}

	for name, want := range map[string]map[string]any{
		"hash":     {"KEY": "value # trailing"},
		"newline":  {"KEY": "line1\nline2"},
		"equals":   {"KEY": "a=b"},
		"leading":  {"KEY": " leading"},
		"trailing": {"KEY": "trailing "},
		"dollar":   {"KEY": "$HOME/bin"},
		"quotes":   {"KEY": `say "hi" & 'bye'`},
		"escape":   {"KEY": `C:\path\to\file`},
		"tab":      {"KEY": "\tvalue\t"},
	} {
		t.Run(name, func(t *testing.T) {
			b, err := codec.Encode(want)
			require.NoError(t, err)

			got := map[string]any{}
			require.NoError(t, codec.Decode(b, got))

			assert.Equal(t, want, got)
		})
	}
}

func TestCodec_Decode(t *testing.T) {
	t.Run("OK", func(t *testing.T) {
		codec := Codec{}

		v := map[string]any{}

		err := codec.Decode([]byte(original), v)
		require.NoError(t, err)

		assert.Equal(t, data, v)
	})

	t.Run("InvalidData", func(t *testing.T) {
		codec := Codec{}

		v := map[string]any{}

		err := codec.Decode([]byte(`invalid data`), v)
		require.Error(t, err)

		t.Logf("decoding failed as expected: %s", err)
	})
}
