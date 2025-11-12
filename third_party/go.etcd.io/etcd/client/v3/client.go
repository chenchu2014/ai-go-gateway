package clientv3

import (
	"context"
	"errors"
	"time"
)

// Config mirrors the real client Config but only exposes fields we need.
type Config struct {
	Endpoints   []string
	DialTimeout time.Duration
}

// ErrClosed indicates the client is closed.
var ErrClosed = errors.New("client closed")

// Client is a lightweight stub implementing Watcher interfaces required by config package.
type Client struct {
	cfg     Config
	closed  bool
	watcher *Watcher
}

// New returns a stub client.
func New(cfg Config) (*Client, error) {
	if len(cfg.Endpoints) == 0 {
		return nil, errors.New("at least one endpoint required")
	}
	return &Client{cfg: cfg, watcher: &Watcher{}}, nil
}

// Close marks the client as closed.
func (c *Client) Close() error {
	c.closed = true
	return nil
}

// Watcher returns the client's watcher.
func (c *Client) Watcher() *Watcher {
	return c.watcher
}

// Watch is a helper proxy to the watcher.
func (c *Client) Watch(ctx context.Context, key string, opts ...OpOption) WatchChan {
	return c.watcher.Watch(ctx, key, opts...)
}

// Watcher implements a minimal Watch interface.
type Watcher struct{}

// WatchChan is a stubbed channel returning immediate result.
type WatchChan <-chan WatchResponse

// OpOption placeholder for options.
type OpOption interface{}

// WatchResponse contains a slice of events.
type WatchResponse struct {
	Canceled bool
	Events   []*Event
	Err      error
}

// Event represents a key change.
type Event struct {
	Kv *KeyValue
}

// KeyValue stores etcd key/value pair.
type KeyValue struct {
	Key   []byte
	Value []byte
}

// Watch implements a non-blocking stub which emits no events.
func (w *Watcher) Watch(ctx context.Context, key string, opts ...OpOption) WatchChan {
	ch := make(chan WatchResponse, 1)
	ch <- WatchResponse{Events: []*Event{}}
	close(ch)
	return ch
}
