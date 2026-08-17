package build

import (
	"sync"
	"time"

	"apkeiz/internal/types"
)

// Registry manages in-memory build jobs and log subscriptions.
type Registry struct {
	mu      sync.RWMutex
	records map[string]*types.BuildRecord
}

func NewRegistry() *Registry {
	return &Registry{
		records: make(map[string]*types.BuildRecord),
	}
}

func (r *Registry) Create(id string) *types.BuildRecord {
	r.mu.Lock()
	defer r.mu.Unlock()

	rec := &types.BuildRecord{
		ID:        id,
		Status:    "building",
		LogCh:     make(chan string, 100),
		CreatedAt: time.Now(),
	}
	r.records[id] = rec
	return rec
}

func (r *Registry) Get(id string) (*types.BuildRecord, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rec, ok := r.records[id]
	return rec, ok
}

func (r *Registry) List() []*types.BuildRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var list []*types.BuildRecord
	for _, rec := range r.records {
		list = append(list, rec)
	}
	return list
}
