package engine

import (
	"bytes"
	"time"
)

// MGet retrieves multiple values by their keys.
func (s *MemoryStore) MGet(keys ...string) map[string][]byte {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[string][]byte, len(keys))
	now := time.Now()

	for _, key := range keys {
		entry, ok := s.data[key]
		if !ok {
			continue
		}

		if !entry.ExpiresAt.IsZero() && now.After(entry.ExpiresAt) {
			continue
		}

		result[key] = bytes.Clone(entry.Value)
	}

	return result
}
