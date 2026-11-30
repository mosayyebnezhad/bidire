package engine

import (
	"sync"
	"time"
)

func New(default_ttl int) *MemoryStore {
	return &MemoryStore{
		data:        make(map[string]Entry),
		default_ttl: default_ttl,
	}
}

type Entry struct {
	Value     []byte
	ExpiresAt time.Time
}

type MemoryStore struct {
	mu          sync.RWMutex
	data        map[string]Entry
	default_ttl int
}
