package inmemorystore

import (
	"sync"
	"testing"
)

func TestAtomicCounter(t *testing.T) {
	c := NewAtomicCounter()

	t.Run("Basic Operations", func(t *testing.T) {
		if val := c.Incr("a"); val != 1 {
			t.Errorf("expected 1, got %d", val)
		}
		if val := c.IncrBy("a", 5); val != 6 {
			t.Errorf("expected 6, got %d", val)
		}
		if val := c.Decr("a"); val != 5 {
			t.Errorf("expected 5, got %d", val)
		}
		if val := c.DecrBy("a", 3); val != 2 {
			t.Errorf("expected 2, got %d", val)
		}
		if val := c.Get("a"); val != 2 {
			t.Errorf("expected 2, got %d", val)
		}
	})

	t.Run("GetAll", func(t *testing.T) {
		c.Clear()
		c.Incr("x")
		c.IncrBy("y", 10)
		data := c.GetAll()
		if len(data) != 2 {
			t.Errorf("expected 2 items, got %d", len(data))
		}
		if data["x"] != 1 || data["y"] != 10 {
			t.Errorf("unexpected data: %v", data)
		}
	})

	t.Run("GetAllAndDelete", func(t *testing.T) {
		c.Clear()
		c.IncrBy("z", 100)
		data := c.GetAllAndDelete()
		if data["z"] != 100 {
			t.Errorf("expected 100, got %d", data["z"])
		}
		if c.Size() != 0 {
			t.Errorf("expected size 0 after GetAllAndDelete, got %d", c.Size())
		}
	})

	t.Run("Concurrency Safety", func(t *testing.T) {
		counter := NewAtomicCounter()
		var wg sync.WaitGroup
		numGoroutines := 100
		numOps := 1000
		key := "concurrent-key"

		wg.Add(numGoroutines)
		for i := 0; i < numGoroutines; i++ {
			go func() {
				defer wg.Done()
				for j := 0; j < numOps; j++ {
					counter.Incr(key)
				}
			}()
		}
		wg.Wait()

		expected := int64(numGoroutines * numOps)
		if val := counter.Get(key); val != expected {
			t.Errorf("expected %d, got %d", expected, val)
		}
	})
}
