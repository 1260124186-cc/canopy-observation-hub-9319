package store

import "sync"

type Memory struct {
	mu   sync.RWMutex
	next map[string]uint64
}

func (m *Memory) NextID(prefix string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.next == nil {
		m.next = make(map[string]uint64)
	}
	m.next[prefix]++
	return prefix + "-" + formatID(m.next[prefix])
}

func formatID(value uint64) string {
	digits := make([]byte, 0, 20)
	if value == 0 {
		return "0"
	}
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}
