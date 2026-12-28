# Explore a live Chart with typed narrowing

This example walks a pipeline's populated Legend alongside a live
`ReleaseChart` instance using `Navigator.Explore` and `sail/live`. Run from
`examples/` with `go run ./explore`.

## Walkthrough

In [`main.go`](main.go), `Pipeline` declares nested `Stage` Regions and `Step`
Landmarks. `ReleaseChart` supplies three live fields that implement
overlapping capability interfaces:

- `Build.Compile` (`SpecialTask`) implements both `SpecialRunnable` and `Runnable`.
- `Package` (`StandardTask`) implements `Runnable`.
- `Bundle` (`GroupTask`) implements both `Runnable` and `Group`.

`run` compiles `Pipeline`, builds its populated Legend from `ReleaseChart`, and
calls `navigator.Explore` with two top-level rules:

1. `stagePath` accumulates the nested stage path prefix.
2. `stepDispatch` uses `live.First` to dispatch each `*Step` to its most
   specific live capability: leaf `SpecialRunnable` (excluding `Group` via
   `live.Not(live.FieldIs[Group]())`), leaf `Runnable`, or `Group`.

Because `Explore` resolves live field pointers directly against `chart`, the
`Run` and `RunSpecial` calls mutate `chart.Build.Compile` and `chart.Package`
in place while `chart.Bundle` is handled only by the `Group` rule.

Expected output:

```text
special:/build/compile
run:/package
group:/bundle (artifacts)
live state: compile="special:/build/compile" package="run:/package" bundle=""
```

[`main_test.go`](main_test.go) verifies both the dispatch order and the live
struct mutations. See [Explore a live Chart](../../manual/live-exploration.md)
for the full contract.
