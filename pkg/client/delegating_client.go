package client

import (
	"context"
	"sync"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// RecentWritesTracker tracks recent ResourceVersions to mitigate stale reads.
type RecentWritesTracker struct {
	mu    sync.RWMutex
	cache map[string]string // Key: "namespace/name/gvk", Value: "resourceVersion"
}

func (t *RecentWritesTracker) Track(key string, rv string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cache[key] = rv
	time.AfterFunc(2*time.Second, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		delete(t.cache, key)
	})
}

func (t *RecentWritesTracker) Get(key string) (string, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	rv, ok := t.cache[key]
	return rv, ok
}

// ... (Existing delegating client implementation would be extended to use this tracker in Update and Get methods) ...