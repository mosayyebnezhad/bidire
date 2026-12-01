package engine

import "time"

type EntrySnapshot struct {
	Value []byte
	TTL   time.Duration
}

func (s *MemoryStore) Storage() map[string]EntrySnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snapshot := make(map[string]EntrySnapshot, len(s.data))

	for key, entry := range s.data {
		ttl := time.Duration(0)

		if !entry.ExpiresAt.IsZero() {
			ttl = time.Until(entry.ExpiresAt)

			if ttl <= 0 {
				continue
			}
		} else {
			ttl = -1
		}

		snapshot[key] = EntrySnapshot{
			Value: append([]byte(nil), entry.Value...),
			TTL:   ttl,
		}
	}

	return snapshot
}
