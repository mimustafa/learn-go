# Day 21 — Quiz Key

1. False. `RWMutex` adds bookkeeping and writer coordination; benchmark the actual workload.
2. To ensure the count is incremented before `Wait` can observe zero and return.
3. No. Go maps require synchronization for concurrent writes (and unsafe concurrent read/write); protect the map or give it one owner.
4. Examples: a blocked channel send/receive, waiting on a never-completed `WaitGroup`, or waiting on a lock whose owner is itself blocked.
