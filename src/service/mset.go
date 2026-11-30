package engine

import (
	"bytes"
)

// MSet stores multiple key-value pairs.
func (s *MemoryStore) MSet(items map[string][]byte) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for key, value := range items {
		s.data[key] = Entry{
			Value: bytes.Clone(value),
		}
	}
}
