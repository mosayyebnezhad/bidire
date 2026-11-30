package engine

import "time"

func (s *MemoryStore) Set(key, value string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry := Entry{
		Value: []byte(value),
	}

	if ttl > 0 {
		entry.ExpiresAt = time.Now().Add(ttl)
	}

	s.data[key] = entry
}
