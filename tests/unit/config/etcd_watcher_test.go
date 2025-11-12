package config_test

import (
	"context"
	"encoding/json"
	"testing"

	"personal/ai-go-gateway/internal/config"

	clientv3 "go.etcd.io/etcd/client/v3"
)

func TestEtcdWatcherProcessesEvents(t *testing.T) {
	w := (&config.EtcdWatcher{}).WithWatchFn(fakeWatchSuccess)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	type payload struct {
		Name string `json:"name"`
	}
	var processed []string
	err := w.WatchPrefix(ctx, "/providers", func(ev config.EtcdEvent) error {
		var data payload
		if err := json.Unmarshal(ev.Value, &data); err != nil {
			t.Fatalf("failed to unmarshal payload: %v", err)
		}
		processed = append(processed, ev.Key+"="+data.Name)
		cancel() // stop after first event
		return context.Canceled
	})
	if err != context.Canceled {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if len(processed) != 1 || processed[0] != "/providers/openai=openai" {
		t.Fatalf("unexpected processed list: %+v", processed)
	}
}

func TestEtcdWatcherDecodeError(t *testing.T) {
	w := (&config.EtcdWatcher{}).WithWatchFn(func(ctx context.Context, prefix string, opts ...clientv3.OpOption) clientv3.WatchChan {
		ch := make(chan clientv3.WatchResponse, 1)
		data := []byte("not-json")
		ch <- clientv3.WatchResponse{
			Events: []*clientv3.Event{
				{Kv: &clientv3.KeyValue{Key: []byte("key"), Value: data}},
			},
		}
		close(ch)
		return ch
	})
	err := w.WatchPrefix(context.Background(), "/prefix", func(ev config.EtcdEvent) error { return nil })
	if err == nil {
		t.Fatalf("expected decode error")
	}
}

func fakeWatchSuccess(ctx context.Context, prefix string, opts ...clientv3.OpOption) clientv3.WatchChan {
	ch := make(chan clientv3.WatchResponse, 1)
	payload := map[string]string{"name": "openai"}
	data, _ := json.Marshal(payload)
	resp := clientv3.WatchResponse{
		Events: []*clientv3.Event{
			{Kv: &clientv3.KeyValue{Key: []byte("/providers/openai"), Value: data}},
		},
	}
	ch <- resp
	go func() {
		<-ctx.Done()
	}()
	close(ch)
	return ch
}
