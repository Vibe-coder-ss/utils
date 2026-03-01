### InMemoryStore Examples

## Key-Value Store

#### Basic Operations

```go
package main

import (
	"fmt"
	"github.com/kashifkhan0771/utils/inmemorystore"
)

func main() {
	store, err := inmemorystore.NewKeyValueStore(1)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	_ = store.Put("session_id", "abc-123")

	val, ok, err := store.Get("session_id")
	if err == nil && ok {
		fmt.Println("Value:", val)
	}

	_ = store.Delete("session_id")
}
```

#### Size Limit and LRU Eviction

```go
package main

import (
	"fmt"
	"strings"
	"github.com/kashifkhan0771/utils/inmemorystore"
)

func main() {
	store, err := inmemorystore.NewKeyValueStore(1)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	value := strings.Repeat("x", 400*1024)
	store.Put("k1", value)
	store.Put("k2", value)

	// Touch k1 so k2 becomes LRU
	store.Get("k1")
	store.Put("k3", value)

	_, ok, _ := store.Get("k2")
	fmt.Println("k2 present?", ok)
}
```

## Atomic Counter

#### Basic Operations

```go
package main

import (
	"fmt"
	"github.com/kashifkhan0771/utils/inmemorystore"
)

func main() {
	c := inmemorystore.NewAtomicCounter()

	c.Incr("visits")
	c.IncrBy("clicks", 10)
	c.Decr("stock")
	c.DecrBy("inventory", 5)

	fmt.Printf("Visits: %d\n", c.Get("visits"))
	fmt.Printf("Clicks: %d\n", c.Get("clicks"))
}
```

#### Flushing Data (Aggregated Metrics)

```go
package main

import (
	"fmt"
	"github.com/kashifkhan0771/utils/inmemorystore"
)

func main() {
	c := inmemorystore.NewAtomicCounter()

	c.IncrBy("user_1:login", 1)
	c.IncrBy("user_2:login", 3)

	data := c.GetAllAndDelete()
	for key, count := range data {
		fmt.Printf("Flushing to DB: %s -> %d\n", key, count)
	}

	fmt.Printf("Store size after flush: %d\n", c.Size())
}
```

#### Concurrent Counter

```go
package main

import (
	"fmt"
	"sync"
	"github.com/kashifkhan0771/utils/inmemorystore"
)

func main() {
	c := inmemorystore.NewAtomicCounter()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Incr("shared_counter")
		}()
	}

	wg.Wait()
	fmt.Printf("Final count: %d\n", c.Get("shared_counter"))
}
```
