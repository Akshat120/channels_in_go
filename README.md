# channels_in_go

## What is a channel ? 
Channel is a communication medium for goroutines.

## Normal Syntax using channel
```
// Declare
ch := make(chan <data-type>)

// Insert
ch <- 1

// Get data which will wait until channel has the data
<-ch
```

# Types of channels

There are 2 types of channels -
1. unbuffered channel 
2. buffered channel

# Questions

Here are 5 **Mid-Level** problems.

At this level, the interviewer assumes you know *how* to launch a goroutine. Now, they are testing if you can **manage** them. Can you limit their number? Can you stop them safely? Can you handle errors?

-----

### 1\. The "Worker Pool" (Concurrency Control)

**The Scenario:** You have 100 URLs to fetch, but you don't want to spawn 100 goroutines at once because it will crash the server or get you rate-limited.
**Task:** "Implement a worker pool with exactly **3 workers** that process a list of 10 integers (jobs). The main function should wait until all jobs are finished."

  * **What they are testing:** Can you use **Buffered Channels** as a queue? Can you coordinate `sync.WaitGroup` with a fixed number of goroutines?
  * **Key Pattern:**
    1.  Create `jobs` channel.
    2.  Start 3 worker goroutines that `range` over `jobs`.
    3.  Send items into `jobs`.
    4.  `close(jobs)` to signal workers to stop.

-----

### 2\. The "Fan-In" (Multiplexing)

**The Scenario:** You are querying two different database shards simultaneously. You want to process the results as soon as *either* of them returns data.
**Task:** "Write a function `merge(cs ...<-chan int) <-chan int` that takes a slice of input channels and returns a single output channel that emits values from all inputs."

```go
func main() {
    ch1 := make(chan int)
    ch2 := make(chan int)
    // ... start goroutines to feed ch1 and ch2 ...
    
    out := merge(ch1, ch2) // Implement this
    for val := range out {
        fmt.Println(val)
    }
}
```

  * **What they are testing:** Can you handle multiple channels? Do you know how to use `sync.WaitGroup` inside a goroutine to close the output channel only when *all* inputs are done?
  * **Key Pattern:** Fan-In pattern.

-----

### 3\. The "Context Cancellation" (Lifecycle Management)

**The Scenario:** You have a long-running background worker (like a log processor). If the main request is cancelled (e.g., user disconnects), the worker must stop immediately to save resources.
**Task:** "Modify this worker function so it stops working and exits if the `context` is cancelled."

```go
func worker(ctx context.Context, jobs <-chan int) {
    for j := range jobs {
        // How do we check ctx here before doing heavy work?
        process(j)
    }
}
```

  * **What they are testing:** Do you understand `ctx.Done()`? Do you know the `select` pattern to check for cancellation *inside* a loop?
  * **Key Concept:** Preemptive cancellation using `select { case <-ctx.Done(): return; default: }`.

-----

### 4\. The "RWMutex" (Read vs Write Optimization)

**The Scenario:** You have a global configuration map that is read thousands of times per second but only updated once every hour.
**Task:** "The standard `sync.Mutex` is slowing down our reads. How would you optimize this code to allow multiple parallel reads but safe writes?"

```go
type ConfigStore struct {
    mu   sync.Mutex
    data map[string]string
}

func (c *ConfigStore) Get(key string) string {
    c.mu.Lock() // This blocks other readers!
    defer c.mu.Unlock()
    return c.data[key]
}
```

  * **What they are testing:** Knowledge of `sync.RWMutex`.
  * **Key Concept:** `RLock()` (Read Lock) allows multiple readers, while `Lock()` (Write Lock) blocks everyone.

-----

### 5\. The "Nil Channel" Trick (Select Logic)

**The Scenario:** You have a `select` loop reading from two channels. One channel closes, but you want to keep reading from the other one without getting into a busy loop of reading "zero values" from the closed channel.
**Task:** "If `ch1` closes, how do you disable that specific `case` in the `select` statement so we only listen to `ch2`?"

```go
select {
case v, ok := <-ch1:
    if !ok {
        // How to "turn off" this case?
    }
    fmt.Println("Received from ch1", v)
case v, ok := <-ch2:
    // ...
}
```

  * **What they are testing:** This is a tricky mechanics question.
  * **Key Concept:** Setting a channel variable to `nil` (`ch1 = nil`) blocks it forever. In a `select`, a `nil` channel is effectively ignored/disabled.

-----

### Summary Table

| Problem | Core Concept | Interviewer Red Flag |
| :--- | :--- | :--- |
| **Worker Pool** | Buffered Channels & WaitGroup | Spawning a goroutine for every single request (unbounded concurrency). |
| **Fan-In** | Merging Streams | Forgetting to close the output channel (causing a deadlock). |
| **Context Cancel** | `ctx.Done()` | Ignoring the context and letting the goroutine run forever. |
| **RWMutex** | Read vs Write Locks | Using `RWMutex` for write-heavy loads (it's actually slower there). |
| **Nil Channel** | Dynamic Select | Thinking you have to `break` the loop and restart a new select. |

Which one of these looks the most difficult? I can walk you through the solution.

