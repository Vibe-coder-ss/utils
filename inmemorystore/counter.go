package inmemorystore

import (
	"sync"
)

// AtomicCounter represents a thread-safe in-memory key-counter store.
type AtomicCounter struct {
	mu   sync.RWMutex
	data map[string]int64
}

// NewAtomicCounter creates and returns a new instance of AtomicCounter.
func NewAtomicCounter() *AtomicCounter {
	return &AtomicCounter{
		data: make(map[string]int64),
	}
}

// Incr increments the counter for the given key by 1.
func (c *AtomicCounter) Incr(key string) int64 {
	return c.IncrBy(key, 1)
}

// IncrBy increments the counter for the given key by the specified value.
func (c *AtomicCounter) IncrBy(key string, value int64) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] += value
	return c.data[key]
}

// Decr decrements the counter for the given key by 1.
func (c *AtomicCounter) Decr(key string) int64 {
	return c.DecrBy(key, 1)
}

// DecrBy decrements the counter for the given key by the specified value.
func (c *AtomicCounter) DecrBy(key string, value int64) int64 {
	return c.IncrBy(key, -value)
}

// Get retrieves the current counter value for the given key.
func (c *AtomicCounter) Get(key string) int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.data[key]
}

// GetAll returns a copy of all current counters.
func (c *AtomicCounter) GetAll() map[string]int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	copy := make(map[string]int64, len(c.data))
	for k, v := range c.data {
		copy[k] = v
	}
	return copy
}

// GetAllAndDelete returns all current counters and clears the store.
// This is useful for flushing aggregated data to a database.
func (c *AtomicCounter) GetAllAndDelete() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()

	data := c.data
	c.data = make(map[string]int64)
	return data
}

// Clear removes all counters from the store.
func (c *AtomicCounter) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data = make(map[string]int64)
}

// Size returns the number of counters in the store.
func (c *AtomicCounter) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return len(c.data)
}
