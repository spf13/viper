package viper

import (
	"bytes"
	"errors"
	"io"
	"runtime"
	"testing"
	"time"
)

type fakeRemoteFactory struct {
	responses <-chan *RemoteResponse
	quit      chan bool
}

func (fakeRemoteFactory) Get(RemoteProvider) (io.Reader, error) {
	return bytes.NewReader(nil), nil
}

func (fakeRemoteFactory) Watch(RemoteProvider) (io.Reader, error) {
	return bytes.NewReader(nil), nil
}

func (f fakeRemoteFactory) WatchChannel(RemoteProvider) (<-chan *RemoteResponse, chan bool) {
	return f.responses, f.quit
}

func withFakeRemote(t *testing.T, factory fakeRemoteFactory) *Viper {
	t.Helper()

	previous := RemoteConfig
	RemoteConfig = factory
	t.Cleanup(func() { RemoteConfig = previous })

	v := New()
	v.SetConfigType("json")
	v.remoteProviders = []*defaultRemoteProvider{{provider: "fake", endpoint: "fake://config", path: "/configs"}}
	return v
}

func waitFor(t *testing.T, condition func() bool) bool {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return condition()
}

// A provider that cannot build its config manager returns a nil channel and a
// nil error. The watch must report that instead of returning nil and leaving a
// goroutine blocked on the nil channel for the life of the process.
func TestWatchRemoteConfigOnChannelNilChannel(t *testing.T) {
	v := withFakeRemote(t, fakeRemoteFactory{responses: nil})

	before := runtime.NumGoroutine()

	if err := v.WatchRemoteConfigOnChannel(); err == nil {
		t.Fatal("expected an error when the provider returns a nil channel")
	}

	if waitFor(t, func() bool { return runtime.NumGoroutine() <= before }) == false {
		t.Fatalf("goroutine leaked: %d before, %d after", before, runtime.NumGoroutine())
	}
}

// When the provider closes its response channel the loop has to end. Receiving
// from a closed channel yields nil, and dereferencing that used to panic.
func TestWatchRemoteConfigOnChannelClosedChannel(t *testing.T) {
	responses := make(chan *RemoteResponse, 2)
	responses <- &RemoteResponse{Value: []byte(`{"key":"value"}`)}
	responses <- nil
	close(responses)

	v := withFakeRemote(t, fakeRemoteFactory{responses: responses})

	if err := v.WatchRemoteConfigOnChannel(); err != nil {
		t.Fatalf("WatchRemoteConfigOnChannel() error = %v", err)
	}

	if ok := waitFor(t, func() bool { return v.GetString("key") == "value" }); !ok {
		t.Fatalf("remote value was not applied, got %q", v.GetString("key"))
	}
}

// An error response carries no value: it must be logged, not unmarshalled.
func TestWatchRemoteConfigOnChannelErrorResponse(t *testing.T) {
	responses := make(chan *RemoteResponse, 2)
	responses <- &RemoteResponse{Error: errors.New("watch failed")}
	responses <- &RemoteResponse{Value: []byte(`{"key":"value"}`)}
	close(responses)

	v := withFakeRemote(t, fakeRemoteFactory{responses: responses})

	if err := v.WatchRemoteConfigOnChannel(); err != nil {
		t.Fatalf("WatchRemoteConfigOnChannel() error = %v", err)
	}

	if ok := waitFor(t, func() bool { return v.GetString("key") == "value" }); !ok {
		t.Fatalf("remote value after an error response was not applied, got %q", v.GetString("key"))
	}
}
