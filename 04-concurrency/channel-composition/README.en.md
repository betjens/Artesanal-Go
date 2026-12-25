# Advanced Channel Composition: `or`, `orDone`, `tee`, and `bridge` (`channel-composition`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

As concurrent pipelines grow, repeating `for { select { case <-ctx.Done(): ... } }` boilerplate inside every consumer obscures domain logic. **Book 02 (*Concurrency in Go*, Ch. 05)** defines four higher-order channel combinators—together with the **`nil`-channel-in-`select` idiom**—that let you compose asynchronous streams as cleanly as Unix pipes.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **`or(channels ...<-chan struct{})`:** merges an arbitrary number of cancellation signals by building a recursive tree of goroutines (3 channels per node + a shared `orDone` channel so the entire tree tears down immediately as soon as **any** input channel closes).
2. **`orDone(ctx, in)`:** wraps reads from a potentially blocked input channel with `ctx.Done()`, allowing downstream consumers to write a clean `for val := range orDone(ctx, in)` loop without nested `select` statements.
3. **`tee(ctx, in)` and the `nil`-channel-in-`select` pattern:**
   - Reading from or sending to a `nil` channel blocks forever; therefore, **inside a `select`, any `case` referencing a `nil` channel is dynamically disabled**.
   - To deliver each item to both `out1` and `out2` regardless of which consumer becomes ready first, `tee` copies `ch1, ch2 := out1, out2` into local variables and runs two `select` iterations: once either branch sends, it sets its local copy (`ch1 = nil` or `ch2 = nil`) so the second iteration is guaranteed to deliver exclusively to the remaining branch.
4. **`bridge(ctx, chanStream)`:** sequentially consumes a channel of channels (`<-chan (<-chan T)`), exposing every inner stream to the caller as a single flat stream.

## 3. Real-World Use Cases

- **`or` (merging cancellation signals):** aborting a long-running worker or transfer as soon as any signal fires first—pod `SIGTERM`, user session revocation, leadership lease loss, or operation deadline.
- **`orDone` (cancellation-safe consumption):** ranging cleanly over streams produced by third-party subsystems without duplicating nested `select` boilerplate in every consumer loop.
- **`tee` (live stream bifurcation using `nil` channels):** delivering every incoming transaction simultaneously to both the primary storage writer and a local audit or anomaly-detection sink.
- **`bridge` (flattening a stream of channels):** clients iterating across paginated remote APIs or rotating log segments where each page/segment opens asynchronously as its own `<-chan Record`, exposing one seamless stream to callers.

## 4. Architectural Thinking and Trade-offs

- **Rate coupling in `tee`:** because `tee` waits until the current item is delivered to both `out1` and `out2` before reading the next item from `in`, **the slower consumer dictates throughput for both**. If a secondary consumer (e.g., non-critical telemetry) must never stall the primary pipeline, place an explicit bounded buffer with a drop/sampling policy in front of it.

## 5. Bad vs Good

```go
// BAD 1: writing a sequential tee `out1 <- v; out2 <- v`
// needlessly blocks out2 when out2 is ready while out1 is busy, and ignores ctx.Done().

// BAD 2: reading a closed channel inside a select loop without disabling it via `ch = nil`:
// a closed channel is ALWAYS ready and returns the zero value immediately, burning 100% CPU!
case v, ok := <-in1:
    if !ok {
        in1 = nil // GOOD: disables this select case while draining the remaining open channel in2.
    }
```

### Common Mistakes
- Closing a `nil` channel (`close(nil)` triggers an immediate runtime `panic`).
- Forgetting to consume both channels returned by `tee`, permanently blocking the sibling consumer after the first element.

## 6. When to Use / When to Avoid

- **Use it:** to encapsulate repetitive channel plumbing inside generic, once-tested combinator functions.
- **Avoid it:** when a straightforward single `select` loop is clearer to readers of the package.

## 7. Running and Testing

From the repository root:

```powershell
go run ./04-concurrency/channel-composition
go test -v -cover ./04-concurrency/channel-composition
```

Expected output:

```text
tee+bridge sums=(6,6)
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [CSP Pipelines, Fan-out/Fan-in, and Future](../csp-pipelines-fanout/README.en.md).
- **Next step:** [Concurrency at Scale](../concurrency-at-scale/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 02 — *Concurrency in Go***: Ch. 05 (*The `or`-channel, `or-done-channel`, `tee-channel`, `bridge-channel`*).
  - **Book 06 — *100 Go Mistakes***: Ch. 08 (*#63 Not being careful with goroutines and loop/select nil channels*).
