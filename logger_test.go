package viper

import (
	"log/slog"
	"testing"
)

func TestWithLoggerNil(t *testing.T) {
	v := NewWithOptions(WithLogger(nil))
	if v.logger == nil {
		t.Fatal("expected default logger to be preserved when WithLogger(nil) is passed")
	}
	v.AddConfigPath(".")
}

func TestWithLoggerCustom(t *testing.T) {
	custom := slog.New(&discardHandler{})
	v := NewWithOptions(WithLogger(custom))
	if v.logger != custom {
		t.Fatal("expected custom logger to be set")
	}
}
