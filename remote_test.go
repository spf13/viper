package viper

import (
	"errors"
	"io"
	"runtime"
	"testing"
	"time"
)

type fakeRemoteConfigFactory struct {
	respc chan *RemoteResponse
}

func (f *fakeRemoteConfigFactory) Get(RemoteProvider) (io.Reader, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeRemoteConfigFactory) Watch(RemoteProvider) (io.Reader, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeRemoteConfigFactory) WatchChannel(RemoteProvider) (<-chan *RemoteResponse, chan bool) {
	return f.respc, make(chan bool)
}

// Closing the response channel must stop the watch goroutine instead of
// leaking it (and panicking on a nil response).
func TestWatchRemoteConfigOnChannelStopsOnClose(t *testing.T) {
	respc := make(chan *RemoteResponse)
	RemoteConfig = &fakeRemoteConfigFactory{respc: respc}
	defer func() { RemoteConfig = nil }()

	v := New()
	v.SetConfigType("json")
	if err := v.AddRemoteProvider("etcd", "http://localhost:2379", "/config.json"); err != nil {
		t.Fatal(err)
	}

	before := runtime.NumGoroutine()
	if err := v.WatchRemoteConfigOnChannel(); err != nil {
		t.Fatal(err)
	}

	respc <- &RemoteResponse{Value: []byte(`{"key": "value"}`)}
	close(respc)

	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatal("watch goroutine did not stop after channel close")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
