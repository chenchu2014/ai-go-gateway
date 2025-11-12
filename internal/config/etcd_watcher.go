package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// EtcdEvent represents a processed watch update.
type EtcdEvent struct {
	Key       string
	Value     []byte
	Revision  int64
	Timestamp time.Time
}

// EtcdWatcher streams tenant/provider configs out of etcd.
type EtcdWatcher struct {
	watchFn func(context.Context, string, ...clientv3.OpOption) clientv3.WatchChan
}

// NewEtcdWatcher wires the watcher to an etcd client.
func NewEtcdWatcher(cli *clientv3.Client) *EtcdWatcher {
	return &EtcdWatcher{
		watchFn: cli.Watch,
	}
}

// WatchPrefix streams JSON documents to the provided handler.
func (w *EtcdWatcher) WatchPrefix(ctx context.Context, prefix string, handler func(EtcdEvent) error) error {
	if w.watchFn == nil {
		return errors.New("watch function not configured")
	}
	ch := w.watchFn(ctx, prefix)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case resp, ok := <-ch:
			if !ok {
				return errors.New("etcd watch channel closed")
			}
			if resp.Canceled {
				if resp.Err != nil {
					return fmt.Errorf("watch canceled: %w", resp.Err)
				}
				return errors.New("watch canceled")
			}
			for _, ev := range resp.Events {
				if !json.Valid(ev.Kv.Value) {
					return fmt.Errorf("failed to decode %s: invalid json", ev.Kv.Key)
				}
				event := EtcdEvent{
					Key:       string(ev.Kv.Key),
					Value:     append([]byte(nil), ev.Kv.Value...),
					Revision:  0,
					Timestamp: time.Now().UTC(),
				}
				if err := handler(event); err != nil {
					return err
				}
			}
		}
	}
}

// WithWatchFn allows tests to override the watch stream.
func (w *EtcdWatcher) WithWatchFn(fn func(context.Context, string, ...clientv3.OpOption) clientv3.WatchChan) *EtcdWatcher {
	w.watchFn = fn
	return w
}
