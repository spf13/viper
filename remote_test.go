package viper

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type watchFactory struct {
	remoteConfigFactory
	responses chan *RemoteResponse
}

func (f watchFactory) WatchChannel(rp RemoteProvider) (<-chan *RemoteResponse, chan bool) {
	if rp.Endpoint() == "unavailable" {
		return nil, nil
	}
	return f.responses, nil
}

func TestWatchRemoteConfigOnChannel(t *testing.T) {
	previous := RemoteConfig
	t.Cleanup(func() { RemoteConfig = previous })
	responses := make(chan *RemoteResponse)
	defer close(responses)

	v := New()
	require.NoError(t, v.AddRemoteProvider("etcd", "unavailable", "/config"))
	RemoteConfig = nil
	require.ErrorIs(t, v.WatchRemoteConfigOnChannel(), errRemoteConfigDisabled)

	RemoteConfig = watchFactory{responses: responses}
	require.Error(t, v.WatchRemoteConfigOnChannel())

	require.NoError(t, v.AddRemoteProvider("etcd", "available", "/config"))
	require.NoError(t, v.WatchRemoteConfigOnChannel())

	select {
	case responses <- nil:
	case <-time.After(5 * time.Second):
		t.Fatal("watcher did not fall back to the available provider")
	}
}

func TestWatchRemoteResponses(t *testing.T) {
	v := New()
	v.SetConfigType("json")
	responses := make(chan *RemoteResponse, 3)
	responses <- nil
	responses <- &RemoteResponse{Value: []byte(`{"version":"valid"}`)}
	responses <- &RemoteResponse{Value: []byte(`{"version":"invalid"}`), Error: errors.New("watch failed")}
	close(responses)

	v.watchRemoteResponses(responses)
	require.Equal(t, "valid", v.GetString("version"))
}
