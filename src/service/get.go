package engine

import (
	"bytes"
	"time"
)

func (s *MemoryStore) Get(key string) ([]byte, bool) {
	s.mu.RLock()
	entry, ok := s.data[key]

	if !ok {
		s.mu.RUnlock()
		return nil, false
	}

	if !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt) {
		s.mu.RUnlock()

		// Remove expired key.
		s.mu.Lock()
		if current, exists := s.data[key]; exists &&
			!current.ExpiresAt.IsZero() &&
			time.Now().After(current.ExpiresAt) {
			delete(s.data, key)
		}
		s.mu.Unlock()

		return nil, false
	}

	value := bytes.Clone(entry.Value)
	s.mu.RUnlock()

	return value, true
}

func (s *MemoryStore) Showtrace() (map[string]Entry, bool) {

	return s.data, true
}
