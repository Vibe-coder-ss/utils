package main

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kashifkhan0771/utils/inmemorystore"
	utlmath "github.com/kashifkhan0771/utils/math"
	utlsort "github.com/kashifkhan0771/utils/sort"
	utlstrings "github.com/kashifkhan0771/utils/strings"
)

func main() {
	// Existing examples
	numbers := []int{42, 5, 18, 3, 29}
	sorted := utlsort.QuickSort(numbers)
	fmt.Println("sorted numbers:", sorted)

	phrase := "open source utilities"
	title := utlstrings.Title(phrase)
	fmt.Println("title case:", title)

	value := -12
	fmt.Println("abs:", utlmath.Abs(value))
	fmt.Println("is odd:", utlmath.IsOdd(value))
	fmt.Println("pow (2^5):", utlmath.IntPow(2, 5))

	fmt.Println("\n--- InMemoryStore KeyValue Demo ---")
	store, err := inmemorystore.NewKeyValueStore(1)
	if err != nil {
		fmt.Println("Failed to create InMemoryStore KeyValueStore:", err)
		return
	}

	// Positive Scenario: Put and Get
	fmt.Println("Scenario: Put and Get")
	_ = store.Put("user:101", "{\"name\": \"Alice\", \"role\": \"admin\"}")
	val, ok, err := store.Get("user:101")
	if err == nil && ok {
		fmt.Printf("Successfully retrieved user:101: %s\n", val)
	}

	// Positive Scenario: Update existing key
	fmt.Println("\nScenario: Update existing key")
	_ = store.Put("user:101", "{\"name\": \"Alice\", \"role\": \"superadmin\"}")
	val, ok, _ = store.Get("user:101")
	if ok {
		fmt.Printf("Updated user:101: %s\n", val)
	}

	// Scenario: Get non-existent key (returns ok=false)
	fmt.Println("\nScenario: Get non-existent key")
	val, ok, err = store.Get("user:999")
	if err == nil && !ok {
		fmt.Printf("Missing key returned ok=false and value=%q\n", val)
	}

	// Negative Scenario: Empty key (still throws error)
	fmt.Println("\nScenario: Empty key")
	err = store.Put("", "invalid")
	if err == inmemorystore.ErrEmptyKey {
		fmt.Println("Caught expected error: key cannot be empty")
	}

	// Idempotent Scenario: Delete
	fmt.Println("\nScenario: Idempotent Delete")
	fmt.Printf("user:101 exists? %v\n", store.Exists("user:101"))
	_ = store.Delete("user:101")
	fmt.Printf("user:101 exists after first delete? %v\n", store.Exists("user:101"))
	err = store.Delete("user:101")
	fmt.Printf("Second delete error (should be nil): %v\n", err)

	// Concurrency Scenario: Last write wins on the same key
	fmt.Println("\nScenario: Concurrent Access (Last Write Wins)")
	sharedKey := "session:shared"
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		_ = store.Put(sharedKey, "value-from-fast-writer")
	}()

	go func() {
		defer wg.Done()
		time.Sleep(25 * time.Millisecond)
		_ = store.Put(sharedKey, "value-from-slow-writer")
	}()

	wg.Wait()
	val, ok, _ = store.Get(sharedKey)
	if ok {
		fmt.Printf("Final value for %s: %s\n", sharedKey, val)
	}

	// Size limit + LRU eviction
	fmt.Println("\nScenario: Size limit + LRU eviction")
	smallStore, err := inmemorystore.NewKeyValueStore(1)
	if err != nil {
		fmt.Println("Failed to create small KeyValueStore:", err)
		return
	}
	largeValue := strings.Repeat("x", 400*1024)
	_ = smallStore.Put("k1", largeValue)
	_ = smallStore.Put("k2", largeValue)
	_, _, _ = smallStore.Get("k1") // touch k1 to make it most recently used
	_ = smallStore.Put("k3", largeValue)
	_, ok, _ = smallStore.Get("k2")
	fmt.Printf("k2 present after LRU eviction? %v\n", ok)
	_, ok, _ = smallStore.Get("k1")
	fmt.Printf("k1 present after LRU eviction? %v\n", ok)

	// Positive Scenario: Size and Clear
	store.Clear()
	fmt.Printf("\nStore size after clear: %d\n", store.Size())

	fmt.Println("\n--- AtomicCounter Demo ---")
	ac := inmemorystore.NewAtomicCounter()

	// Operations
	ac.Incr("page_views")
	ac.IncrBy("api_calls", 10)
	ac.Decr("active_sessions") // -1
	ac.Incr("page_views")

	fmt.Printf("Page Views: %d\n", ac.Get("page_views"))
	fmt.Printf("API Calls: %d\n", ac.Get("api_calls"))
	fmt.Printf("Active Sessions: %d\n", ac.Get("active_sessions"))

	// Concurrent increments
	fmt.Println("\nScenario: Concurrent Increments")
	var acWg sync.WaitGroup
	for i := 0; i < 100; i++ {
		acWg.Add(1)
		go func() {
			defer acWg.Done()
			ac.Incr("concurrent_hits")
		}()
	}
	acWg.Wait()
	fmt.Printf("Concurrent Hits: %d\n", ac.Get("concurrent_hits"))

	// Flush data
	fmt.Println("\nScenario: GetAllAndDelete (Flush)")
	allData := ac.GetAllAndDelete()
	fmt.Printf("Flushed counts: %v\n", allData)
	fmt.Printf("Store size after flush: %d\n", ac.Size())
}
