package engine

import (
	"time"
)

func (s *MemoryStore) TTLGet(key string) (time.Duration, bool) {
	s.mu.RLock()
	entry, ok := s.data[key]

	if !ok {
		s.mu.RUnlock()
		return 0, false
	}

	if entry.ExpiresAt.IsZero() {
		s.mu.RUnlock()
		return 0, true // No expiration
	}

	remaining := time.Until(entry.ExpiresAt)
	s.mu.RUnlock()

	if remaining <= 0 {
		// Remove expired key.
		s.mu.Lock()

		if current, exists := s.data[key]; exists &&
			!current.ExpiresAt.IsZero() &&
			!time.Now().Before(current.ExpiresAt) {
			delete(s.data, key)
		}

		s.mu.Unlock()
		return 0, false
	}

	return remaining, true
}
