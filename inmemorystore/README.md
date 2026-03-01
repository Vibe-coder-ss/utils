### InMemoryStore

InMemoryStore bundles an in-memory key-value cache with an atomic counter store. Both components are isolated with their own locks so counter operations never block key-value reads/writes.

## Key-Value Store

### Features
- **Size Bound**: Requires a max size in MB at initialization to cap memory usage.
- **LRU Eviction**: Removes least-recently-used entries when the cache is full.
- **Go Map-like Get**: `Get` returns `(value, ok, err)` so you can distinguish missing keys from empty values.
- **Idempotent Delete**: `Delete` does not return an error if the key is missing.

### Usage

```go
import "github.com/kashifkhan0771/utils/inmemorystore"

kv, err := inmemorystore.NewKeyValueStore(1) // 1 MB limit
if err != nil {
	panic(err)
}

_ = kv.Put("user:1", "John Doe")
val, ok, _ := kv.Get("user:1")
_ = kv.Delete("user:1")
```

## Atomic Counter

### Features
- **Thread-Safe**: All operations are protected by locks.
- **Atomic Operations**: Increment/decrement actions are atomic.
- **Batch Retrieval**: `GetAll` snapshots counters; `GetAllAndDelete` flushes.

### Usage

```go
import "github.com/kashifkhan0771/utils/inmemorystore"

counter := inmemorystore.NewAtomicCounter()

counter.Incr("page_views")
counter.IncrBy("api_calls", 10)

val := counter.Get("page_views")

snapshot := counter.GetAllAndDelete()
```

For more examples, check out [EXAMPLES.md](/inmemorystore/EXAMPLES.md).
