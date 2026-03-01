package inmemorystore

import (
	"container/list"
	"errors"
	"sync"
)

const bytesPerMB = 1024 * 1024

var (
	// ErrEmptyKey is returned when an empty string is provided as a key.
	ErrEmptyKey = errors.New("key cannot be empty")
	// ErrInvalidMaxSize is returned when max size is not a positive value.
	ErrInvalidMaxSize = errors.New("max size must be greater than zero")
	// ErrEntryTooLarge is returned when a single entry exceeds max size.
	ErrEntryTooLarge = errors.New("entry size exceeds max cache size")
)

// EvictionPolicy defines a policy used to evict keys from the store.
type EvictionPolicy interface {
	OnGet(key string)
	OnPut(key string)
	OnDelete(key string)
	Evict() (string, bool)
	Clear()
}

type kvEntry struct {
	value string
	size  int
}

// KeyValueStore represents a thread-safe in-memory key-value store.
type KeyValueStore struct {
	mu        sync.RWMutex
	data      map[string]kvEntry
	policy    EvictionPolicy
	maxBytes  int
	usedBytes int
}

// NewKeyValueStore creates and returns a new instance of KeyValueStore with the default LRU policy.
func NewKeyValueStore(maxSizeMB int) (*KeyValueStore, error) {
	return NewKeyValueStoreWithPolicy(maxSizeMB, NewLRU())
}

// NewKeyValueStoreWithPolicy creates and returns a new instance of KeyValueStore with a custom eviction policy.
func NewKeyValueStoreWithPolicy(maxSizeMB int, policy EvictionPolicy) (*KeyValueStore, error) {
	if maxSizeMB <= 0 {
		return nil, ErrInvalidMaxSize
	}
	if policy == nil {
		policy = NewLRU()
	}

	return &KeyValueStore{
		data:     make(map[string]kvEntry),
		policy:   policy,
		maxBytes: maxSizeMB * bytesPerMB,
	}, nil
}

type lru struct {
	list    *list.List
	entries map[string]*list.Element
}

type lruEntry struct {
	key string
}

// NewLRU creates a new LRU eviction policy.
func NewLRU() EvictionPolicy {
	return &lru{
		list:    list.New(),
		entries: make(map[string]*list.Element),
	}
}

func (l *lru) OnGet(key string) {
	l.touch(key)
}

func (l *lru) OnPut(key string) {
	l.touch(key)
}

func (l *lru) OnDelete(key string) {
	if elem, ok := l.entries[key]; ok {
		l.list.Remove(elem)
		delete(l.entries, key)
	}
}

func (l *lru) Evict() (string, bool) {
	elem := l.list.Back()
	if elem == nil {
		return "", false
	}
	entry := elem.Value.(lruEntry)
	l.list.Remove(elem)
	delete(l.entries, entry.key)
	return entry.key, true
}

func (l *lru) Clear() {
	l.list.Init()
	l.entries = make(map[string]*list.Element)
}

func (l *lru) touch(key string) {
	if elem, ok := l.entries[key]; ok {
		l.list.MoveToFront(elem)
		return
	}
	l.entries[key] = l.list.PushFront(lruEntry{key: key})
}

// Put adds or updates a value for the given key in the store.
func (s *KeyValueStore) Put(key, value string) error {
	if key == "" {
		return ErrEmptyKey
	}

	entrySize := sizeForEntry(key, value)
	if entrySize > s.maxBytes {
		return ErrEntryTooLarge
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	previous, exists := s.data[key]
	if exists {
		s.usedBytes -= previous.size
	}

	if err := s.ensureCapacity(entrySize); err != nil {
		if exists {
			s.usedBytes += previous.size
			s.data[key] = previous
		}
		return err
	}

	s.data[key] = kvEntry{value: value, size: entrySize}
	s.usedBytes += entrySize
	s.policy.OnPut(key)
	return nil
}

// Get retrieves the value associated with the given key from the store.
// It returns the value, a boolean indicating if the key exists, and an error for invalid input.
func (s *KeyValueStore) Get(key string) (string, bool, error) {
	if key == "" {
		return "", false, ErrEmptyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		return "", false, nil
	}

	s.policy.OnGet(key)
	return entry.value, true, nil
}

// Delete removes the entry for the given key from the store.
// If the key is not present, it does nothing and returns nil.
// This operation is idempotent.
func (s *KeyValueStore) Delete(key string) error {
	if key == "" {
		return ErrEmptyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if entry, ok := s.data[key]; ok {
		s.usedBytes -= entry.size
		delete(s.data, key)
		s.policy.OnDelete(key)
	}
	return nil
}

// Exists checks if a key is present in the store.
func (s *KeyValueStore) Exists(key string) bool {
	if key == "" {
		return false
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	_, ok := s.data[key]
	return ok
}

// Size returns the number of entries in the store.
func (s *KeyValueStore) Size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.data)
}

// UsedBytes returns the current size used by the store in bytes.
func (s *KeyValueStore) UsedBytes() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.usedBytes
}

// MaxBytes returns the maximum cache size in bytes.
func (s *KeyValueStore) MaxBytes() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.maxBytes
}

// Clear removes all entries from the store.
func (s *KeyValueStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data = make(map[string]kvEntry)
	s.usedBytes = 0
	s.policy.Clear()
}

func (s *KeyValueStore) ensureCapacity(needed int) error {
	for s.usedBytes+needed > s.maxBytes {
		key, ok := s.policy.Evict()
		if !ok {
			return ErrEntryTooLarge
		}
		entry, exists := s.data[key]
		if !exists {
			continue
		}
		delete(s.data, key)
		s.usedBytes -= entry.size
	}
	return nil
}

func sizeForEntry(key, value string) int {
	return len(key) + len(value)
}
