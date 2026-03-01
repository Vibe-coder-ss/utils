package inmemorystore

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func TestKVStore(t *testing.T) {
	s, err := NewKeyValueStore(1)
	if err != nil {
		t.Fatalf("expected no error creating store, got %v", err)
	}

	t.Run("Put and Get", func(t *testing.T) {
		err := s.Put("key1", "value1")
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}

		val, ok, err := s.Get("key1")
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if !ok {
			t.Error("expected key1 to exist")
		}
		if val != "value1" {
			t.Errorf("expected value1, got %v", val)
		}
	})

	t.Run("Get non-existent key", func(t *testing.T) {
		val, ok, err := s.Get("nonexistent")
		if err != nil {
			t.Errorf("expected no error for non-existent key, got %v", err)
		}
		if ok {
			t.Error("expected ok to be false for non-existent key")
		}
		if val != "" {
			t.Errorf("expected empty string for non-existent key, got %q", val)
		}
	})

	t.Run("Empty key error", func(t *testing.T) {
		err := s.Put("", "value")
		if err != ErrEmptyKey {
			t.Errorf("expected ErrEmptyKey, got %v", err)
		}

		_, ok, err := s.Get("")
		if err != ErrEmptyKey {
			t.Errorf("expected ErrEmptyKey, got %v", err)
		}
		if ok {
			t.Error("expected ok to be false for empty key")
		}
	})

	t.Run("Delete (Idempotent)", func(t *testing.T) {
		s.Put("key2", "value2")
		err := s.Delete("key2")
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}

		val, ok, err := s.Get("key2")
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if ok {
			t.Error("expected ok to be false after delete")
		}
		if val != "" {
			t.Errorf("expected empty string after delete, got %q", val)
		}

		// Second delete should also succeed without error
		err = s.Delete("key2")
		if err != nil {
			t.Errorf("expected no error on second delete, got %v", err)
		}
	})

	t.Run("Exists", func(t *testing.T) {
		s.Put("key3", "value3")
		if !s.Exists("key3") {
			t.Error("expected key3 to exist")
		}
		if s.Exists("key4") {
			t.Error("expected key4 to not exist")
		}
	})

	t.Run("Size and Clear", func(t *testing.T) {
		s.Clear()
		if s.Size() != 0 {
			t.Errorf("expected size 0 after clear, got %d", s.Size())
		}

		s.Put("a", "1")
		s.Put("b", "2")
		if s.Size() != 2 {
			t.Errorf("expected size 2, got %d", s.Size())
		}

		s.Clear()
		if s.Size() != 0 {
			t.Errorf("expected size 0 after clear, got %d", s.Size())
		}
	})

	t.Run("Size limit and LRU eviction", func(t *testing.T) {
		store, err := NewKeyValueStore(1)
		if err != nil {
			t.Fatalf("expected no error creating store, got %v", err)
		}

		value := strings.Repeat("a", 400*1024)
		if err := store.Put("k1", value); err != nil {
			t.Fatalf("expected to put k1, got %v", err)
		}
		if err := store.Put("k2", value); err != nil {
			t.Fatalf("expected to put k2, got %v", err)
		}

		_, ok, _ := store.Get("k1")
		if !ok {
			t.Fatal("expected k1 to exist")
		}
		_, ok, _ = store.Get("k2")
		if !ok {
			t.Fatal("expected k2 to exist")
		}

		// Make k1 most recently used
		_, _, _ = store.Get("k1")

		if err := store.Put("k3", value); err != nil {
			t.Fatalf("expected to put k3, got %v", err)
		}

		_, ok, _ = store.Get("k2")
		if ok {
			t.Error("expected k2 to be evicted via LRU")
		}
		_, ok, _ = store.Get("k1")
		if !ok {
			t.Error("expected k1 to remain after LRU eviction")
		}
		_, ok, _ = store.Get("k3")
		if !ok {
			t.Error("expected k3 to exist after insert")
		}
	})

	t.Run("Reject entry larger than max size", func(t *testing.T) {
		store, err := NewKeyValueStore(1)
		if err != nil {
			t.Fatalf("expected no error creating store, got %v", err)
		}

		value := strings.Repeat("a", bytesPerMB+1)
		err = store.Put("too-large", value)
		if err != ErrEntryTooLarge {
			t.Fatalf("expected ErrEntryTooLarge, got %v", err)
		}
	})

	t.Run("Concurrency Safety", func(t *testing.T) {
		store, err := NewKeyValueStore(1)
		if err != nil {
			t.Fatalf("expected no error creating store, got %v", err)
		}
		var wg sync.WaitGroup
		key := "shared-key"
		valueA := "value-a"
		valueB := "value-b"

		wg.Add(2)

		go func() {
			defer wg.Done()
			_ = store.Put(key, valueA)
		}()

		go func() {
			defer wg.Done()
			time.Sleep(25 * time.Millisecond)
			_ = store.Put(key, valueB)
		}()

		wg.Wait()

		val, ok, err := store.Get(key)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if !ok {
			t.Error("expected key to exist after concurrent writes")
		}
		if val != valueB {
			t.Errorf("expected last write to win (%s), got %s", valueB, val)
		}
	})
}
