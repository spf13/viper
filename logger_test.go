package viper

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWithLoggerNilKeepsDefault(t *testing.T) {
	v := NewWithOptions(WithLogger(nil))

	assert.NotNil(t, v.logger)
	assert.NotPanics(t, func() { v.AddConfigPath(".") })
}
