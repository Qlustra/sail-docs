# Explore a live Chart

`Navigator.Explore` walks a populated **Legend** together with a live **Chart**
instance. It gives encounter callbacks checked access to each token's
corresponding live Chart field, supports typed narrowing on both the Legend
marker and the live field, and stops immediately on the first error.

Live selectors, boolean conditions, rules, `Encounter`, and point-wise
`ResolveField` and `ResolveValue` live in the `github.com/qlustra/sail/live`
subpackage (mirroring `sail/legend`). Keeping them in a separate package ensures
Legend-only `Survey`, `Course`, and `Next` selectors cannot be mixed with live
`Explore` rules at compile time.

## Choosing between Survey, Course, ResolveField/ResolveValue, and Explore

| Need | Use | Takes live Chart? | Validates `T` against Legend? | Can fail fast? |
| --- | --- | --- | --- | --- |
| Walk populated Legend IR (metadata, help, structure) | `Survey` | No | No | No |
| Find one or more typed routes matching a static path | `Course` | No | Yes (`Plot.Prepare`) | Returns `ErrNoRoute` / `ErrAmbiguousRoute` |
| Narrow one already-selected `Region`/`Landmark` to a live pointer/interface `C` | `live.ResolveField` | Yes | No (sealed to `live.Occurrence`) | Yes (`(C, bool, error)`) |
| Get Intel's `*capture.ValueInterrogator` for one already-selected `Region`/`Landmark` | `live.ResolveValue` | Yes | No (sealed to `live.Occurrence`) | Yes (`(*capture.ValueInterrogator, error)`) |
| Walk populated Legend alongside a live Chart instance | `Explore` | Yes | No | Yes (`(P, error)`) |

`Survey` remains purely over the populated Legend with no live Chart instance
and no error path. Use `live.ResolveField` or `live.ResolveValue` when you
already have a specific populated occurrence (for instance from `Course` or
`Next`) and want its live field without walking the whole tree; see
[Find the corresponding live Chart field](chart-location.md) for their full
contracts. Reach for `Explore` when a framework would otherwise wrap `Survey`
with manual `ChartLocation.Resolve` calls, extra live-type checks, and a
sticky error guard.

## Core concepts

### `live.Encounter`

`live.Encounter` mirrors `sail.Encounter` and adds the resolved live Chart
field and its recorded location:

- `Depth() int` — token steps from the Legend root (root is depth zero,
  immediate tokens are depth one).
- `LaneID() string` — enclosing Lane ID, or empty for an unnamed Lane.
- `Location() *sail.ChartLocation` — an independent snapshot of the token's
  recorded [Chart location](chart-location.md).
- `Field() *capture.ValueInterrogator` — Intel's handle to the actual live
  Chart field (`Address()`, `AsStruct()`, `Invoke(...)`), without copying the
  underlying storage.

### `Navigator.Explore`

`Explore` accepts an already-populated `legend *L` so frameworks can continue
to cache populated Legend models across many live Chart instances:

```go
err := navigator.Explore(model, &chart, sail.ChartOrder, seed, rules...)
```

- Siblings follow `order` (`sail.ChartOrder` or `sail.LegendOrder`), matching
  `Survey`.
- Prefix propagation matches `Survey`: each top-level rule sees the prefix
  returned by the previous matching rule at that token, and each child inherits
  its parent's final prefix by value.
- Traversal is depth-first. Skipping a token filters encounters, not descent.
- The first non-nil `error` (from preflight validation, root-type mismatch,
  live resolution, or a callback) stops the walk immediately and is returned.

### Separating narrowing from filtering

A live rule separates two distinct jobs:

1. **Narrowing** establishes the static Go types handed to the callback:
   - **Legend marker type `T`:** `live.Select[T](predicates...)` (or
     `live.AnySpot()` when the callback does not need a specific marker type).
   - **Live Chart field type `C`:** `.Field[C](predicates...)` on a live
     selector.
2. **Filtering** decides whether the candidate qualifies without changing the
   callback's parameter types:
   - Attach boolean conditions with `.Where(conds...)` (before or after
     `.Field[C]()`).
   - Compose conditions with `live.And`, `live.Or`, and `live.Not`.

Keeping those two jobs separate avoids ambiguous callback types for `And`, `Or`,
and `Not`. You only need a common marker type `T` if your callback uses the
marker, and you only need a common field type `C` if your callback wants a
typed live field.

## Selectors, conditions, and dispatch

### Selectors

- **`live.Select[T](predicates ...func(T) bool)`** — narrows the stored Legend
  marker pointer to `T` (a concrete pointer or interface implemented by that
  pointer), optionally filtered by at most one non-nil predicate.
- **`live.AnySpot()`** — explicit wildcard selector matching any populated
  Legend token without narrowing its marker type.
- **`.InLane(id string)`** — restricts eligibility to tokens in a named Lane
  (nonempty `id`).
- **`.Where(conds ...live.Condition)`** — attaches one or more boolean
  conditions (combined with implicit `And`). Chainable multiple times, both
  before and after `.Field[C]()`.
- **`.Field[C](predicates ...func(C) bool)`** — narrows the resolved live
  Chart field pointer (`field.Address()`) to `C` (a concrete pointer or
  interface implemented by that pointer), optionally filtered by at most one
  non-nil predicate.
- **`.Encounter(reduce)`** — builds a `live.Rule[P]`. On `live.Selector[T]`,
  `reduce` has signature `func(live.Encounter, P, T) (P, error)`. On
  `live.FieldSelector[T, C]`, `reduce` has signature
  `func(live.Encounter, P, T, C) (P, error)`.

### Conditions

Conditions interrogate the current encounter candidate without changing the
callback's static types:

| Condition | Matches when | Resolves live field? |
| --- | --- | --- |
| `live.MarkerIs[T]()` | The Legend marker pointer satisfies `T` | No |
| `live.FieldIs[C]()` | The live Chart field pointer satisfies `C` | Yes |
| `live.InLane(id)` | The enclosing Lane's ID equals `id` | No |
| `live.And(conds...)` | Every condition matches (short-circuits left-to-right) | Only if reached |
| `live.Or(conds...)` | At least one condition matches (short-circuits left-to-right) | Only if reached |
| `live.Not(cond)` | The condition does not match | Only if `cond` does |

### Rule composition

Top-level `Explore` runs **every** matching `live.Rule[P]` in registration
order, piping the prefix `P` through each match. Wrap a group of rules in
**`live.First(rules ...live.Rule[P])`** when at most the **first** matching
rule in that group should run for a given token. `First` returns a
`live.Rule[P]` and can be nested or combined alongside other top-level rules.

## Usage patterns

### Unnarrowed live walk

When you want each matching declaration alongside its live field handle or
address:

```go
err := navigator.Explore(model, &chart, sail.ChartOrder, "",
	live.Select[*Stage]().Encounter(
		func(at live.Encounter, prefix string, stage *Stage) (string, error) {
			next := prefix + "/" + stage.Name.Get()
			addr, check := at.Field().Address()
			if !check.OK() {
				return prefix, errors.New(check.Why())
			}
			// record (at.Location(), addr, next)
			return next, nil
		},
	),
	live.Select[*Job]().Encounter(
		func(at live.Encounter, prefix string, job *Job) (string, error) {
			addr, check := at.Field().Address()
			if !check.OK() {
				return prefix, errors.New(check.Why())
			}
			// record (at.Location(), addr, prefix+"/"+job.Name.Get())
			return prefix, nil
		},
	),
)
```

### Narrowing with exclusion (`Not` + `FieldIs`)

When a field type may belong to multiple roles and a rule should apply only to
leaf occurrences:

```go
live.Select[StepMarker]().
	Where(live.Not(live.FieldIs[Group]())).
	Field[Runnable]().
	Encounter(func(at live.Encounter, state State, step StepMarker, target Runnable) (State, error) {
		return state, target.Run()
	})
```

### Multiple memberships (`Or`)

```go
live.Select[StepMarker]().
	Where(live.Or(
		live.FieldIs[*BuildStep](),
		live.FieldIs[*DeployStep](),
	)).
	Encounter(func(at live.Encounter, state State, step StepMarker) (State, error) {
		// handle either step type via at.Field()
		return state, nil
	})
```

### First-match capability dispatch (`First`)

When a live field may implement overlapping capability interfaces and only the
most specific registered handler should run:

```go
err := navigator.Explore(model, &chart, sail.ChartOrder, state,
	live.First(
		live.Select[StepMarker]().
			Field[SpecialRunnable]().
			Encounter(func(at live.Encounter, s State, _ StepMarker, target SpecialRunnable) (State, error) {
				return s, target.RunSpecial()
			}),
		live.Select[StepMarker]().
			Field[Runnable]().
			Encounter(func(at live.Encounter, s State, _ StepMarker, target Runnable) (State, error) {
				return s, target.Run()
			}),
	),
)
```

### Composing orthogonal rules

Because `live.First` returns a `live.Rule[P]`, independent groups can run at
the same token without mixing their dispatch policies:

```go
err := navigator.Explore(model, &chart, sail.ChartOrder, state,
	live.First(nodeRules...),
	live.First(leafHandlerRules...),
	live.First(groupRules...),
)
```

### Wildcard marker matching

When you care only about the live field type and not which Legend marker holds
it:

```go
live.AnySpot().
	Field[Validatable]().
	Encounter(func(at live.Encounter, s State, _ any, v Validatable) (State, error) {
		return s, v.Validate()
	})
```

## Preflight validation and execution semantics

### Upfront preflight checks

Before walking any tokens, `Explore` validates:

- A compiled non-nil `Navigator`, non-nil populated `legend`, and valid
  `TraversalOrder` (`sail.ChartOrder` or `sail.LegendOrder`).
- `chart` is a non-nil pointer to a struct (rejects `nil`, non-pointers, and
  pointers to non-structs even on an empty Legend).
- Every rule — recursively, including rules nested inside `live.First(...)` —
  is valid: no zero-value `live.Rule[P]{}`, no nil callback, no deferred
  selector errors, and no empty or zero-value combinators (`And()`, `Or()`,
  `First()`, `Not(live.Condition{})`, `Where()`, `InLane("")`).

### Root-type check and lazy resolution

- **Root-type check on first present token:** `legend.Legend` does not record a
  `ChartLocation` itself (only `Region` and `Landmark` occurrences do). When
  `Explore` encounters the first present token, it verifies that `chart`'s
  struct element type matches that token's recorded `ChartType` without
  resolving the field. This catches a mismatched Chart root type even when no
  rule matches any token.
- **Lazy, once-per-token field resolution:** Sail reads each token's internal
  location directly without copying a snapshot per node. Live resolution runs
  only when a rule or condition actually needs the live field, and at most once
  per token even when multiple rules inspect it.

### Condition short-circuiting and error propagation

- `And` and `Or` evaluate left-to-right and stop as soon as the outcome is
  known. Place cheap Legend-level checks (`Select[T]`, `InLane`, `MarkerIs`)
  before live-field checks (`FieldIs`, `Field[C]`).
- Evaluation errors (such as a live field resolution failure) are always
  failure signals: they propagate immediately out of `And`, `Or`, `Not`,
  `First`, and `Explore`. `Not` never flips an error into a match.
- A non-nil error returned by an encounter callback stops `Explore` immediately
  and is returned.

### Pointer and type-checking contract

- **Value-only Chart fields:** `Field[C]` and `FieldIs[C]` test
  `field.Address()` — the pointer to the live field slot (`*FieldType`), not a
  value copy. Pass `*MyStruct` or an interface implemented by `*MyStruct`; a
  non-pointer struct type will not match.
- **No Legend-membership validation:** Just like `Survey`, `Explore` does not
  check whether `T` or `C` appears in the compiled Legend grammar. No rule
  matching any token is normal behavior. Use a prepared [Course](navigation.md)
  when static Legend reachability must be checked ahead of time.
- **No built-in panic recovery:** `Explore` invokes callbacks using ordinary Go
  calls, matching `Survey`. When a framework needs panic-checked invocation of
  interface methods on arbitrary structs, wrap those calls at the framework
  boundary (for example, via Intel's `at.Field().AsStruct().Invoke(...)`).
- **Caller-owned synchronization:** Neither `Explore` nor `live.Encounter`
  retains `chart` after returning. Concurrent access to mutable live Chart
  state remains the caller's responsibility.

[Previous: Find the corresponding live Chart field](chart-location.md) · [Contents](readme.md)
