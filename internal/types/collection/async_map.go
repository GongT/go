package collection

import (
	"iter"
	"sync"
)

type AsyncMap[T any] struct {
	mu   sync.Mutex
	data map[string]T
}

func NewAsyncMap[T any]() *AsyncMap[T] {
	return &AsyncMap[T]{
		data: make(map[string]T),
	}
}

func (m *AsyncMap[T]) Get(key string) (T, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	value, ok := m.data[key]
	return value, ok
}

func (m *AsyncMap[T]) Set(key string, value T) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.data == nil {
		m.data = make(map[string]T)
	}
	m.data[key] = value
}

func (m *AsyncMap[T]) Delete(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.data, key)
}

func (m *AsyncMap[T]) Lock[R any](worker func(data map[string]T) R) R {
	m.mu.Lock()
	defer m.mu.Unlock()

	return worker(m.data)
}

func (m *AsyncMap[T]) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	return len(m.data)
}

func (m *AsyncMap[T]) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.data = make(map[string]T)
}

func (m *AsyncMap[T]) GetOrDefault(key string, defaultValue T) T {
	m.mu.Lock()
	defer m.mu.Unlock()

	value, ok := m.data[key]
	if !ok {
		return defaultValue
	}
	return value
}

func (m *AsyncMap[T]) GetOrCompute(key string, compute func() T) T {
	m.mu.Lock()
	defer m.mu.Unlock()

	value, ok := m.data[key]
	if !ok {
		value = compute()
		if m.data == nil {
			m.data = make(map[string]T)
		}
		m.data[key] = value
	}
	return value
}

func (m *AsyncMap[T]) Swap(key string, value T) (oldValue T, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	oldValue, ok = m.data[key]
	if !ok && m.data == nil {
		m.data = make(map[string]T)
	}
	m.data[key] = value
	return oldValue, ok
}

func (m *AsyncMap[T]) Merge(other iter.Seq2[string, T]) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.data == nil {
		m.data = make(map[string]T)
	}
	for key, value := range other {
		m.data[key] = value
	}
}
