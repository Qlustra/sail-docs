# Find the corresponding live Chart field

A populated Legend describes occurrences from a Chart **type**; it does not
hold the application’s live Chart instance. When a framework needs the actual
field corresponding to an occurrence, the token’s **ChartLocation** bridges
that gap. It records where the field is, and the framework can resolve that
location against a suitable instance later.

This is distinct from reading a Feature’s captured tag value or a Barrel’s
captured provider result. Those describe declarations in the populated model;
resolving a location gives checked access to live storage. Sail does not parse
runtime arguments, choose an operation, or dispatch it merely by resolving a
field.

## A location is a snapshot of correspondence

Present Region and Landmark occurrences expose `ChartLocation()`. Check its
result: an absent occurrence has no location. A successful location records
the exact root Chart Go type and a root-relative Go field-index path.
`ChartType()` gives an independent type interrogator, and `Index()` returns a
copy of the path. The path counts ignored Chart fields and includes embedding
steps where applicable. It is not an index into a Spot’s model slice.

The same location can be resolved against different instances of its recorded
root type. Model occurrence presence, a Feature’s presence, and the contents of
a live field are separate facts.

## Static field introspection (`FieldType`, `FieldNames`, `FieldPath`)

When a framework needs the static Go type or human-readable field path of an
occurrence—for example during compile-time validation or help rendering—it does
not need a live Chart instance or a manual reflection walk over `ChartType()`
and `Index()`:

- `location.FieldType()` returns Intel's `*capture.TypeInterrogator` for the
  declared Chart field (preserving a terminal pointer type as-is).
- `location.FieldNames()` returns an independent `[]string` of Go struct field
  names from the Chart root along `Index()` (including embedding step names for
  promoted fields).
- `location.FieldPath()` returns `FieldNames()` joined with `"."` (for example,
  `"Main.Branch.Files"`).

```go
location, check := job.ChartLocation()
if !check.OK() {
    return fmt.Errorf("locate job: %s", check.Why())
}
fieldType, check := location.FieldType()
if !check.OK() {
    return fmt.Errorf("inspect job type: %s", check.Why())
}
fieldPath, check := location.FieldPath()
if !check.OK() {
    return fmt.Errorf("inspect job path: %s", check.Why())
}
```

All three are purely static: they never construct a Chart instance, return
independent values safe for callers to mutate, and fail cleanly on nil or
unpopulated locations.

## Point-wise live resolution (`live.ResolveField` and `live.ResolveValue`)

When a framework already holds a populated `Region` or `Landmark` occurrence
(for example from [navigation](navigation.md) via `Course` or `Next`, or from a
field on the populated Legend), `sail/live` provides two single-occurrence
entry points taking the sealed `live.Occurrence` interface (satisfied only by
types embedding `legend.Region` or `legend.Landmark`):

### Narrowing to a Go type (`live.ResolveField`)

Use `live.ResolveField[C](marker, chart)` when you want a specific live field
pointer or capability interface directly:

```go
destination, ok, err := live.ResolveField[*string](job, &chart)
if err != nil {
    return fmt.Errorf("resolve job: %w", err)
}
if !ok {
    return fmt.Errorf("job field does not satisfy *string")
}
*destination = "release"
```

It returns three distinct outcomes:

- **`(bound, true, nil)`** — the live field resolved cleanly and its addressable
  slot pointer (`field.Address()`) satisfies `C`.
- **`(zero, false, nil)`** — the live field resolved cleanly, but its slot
  pointer does not satisfy `C`. This is not an error, so frameworks can handle
  optional capability interfaces cleanly and format their own domain errors for
  required ones.
- **`(zero, false, err)`** — the marker is nil, invalid, or unpopulated; `chart`
  is nil, not a pointer to the exact recorded Chart root type, or fails
  resolution/addressing.

Like `live.Field[C]` in [live exploration](live-exploration.md), `ResolveField`
tests the addressable pointer to the live field slot (`field.Address()`), not a
value copy: pass a concrete pointer type or an interface implemented by that
pointer (a non-pointer struct type will not match). Passing `C = any` returns
the untyped addressable slot pointer when a caller wants to check several
independent interfaces without resolving again. `ResolveField` does not retain
`chart`, allocate missing pointers, or copy values.

### Direct checked storage handle (`live.ResolveValue`)

Use `live.ResolveValue(marker, chart)` when you want Intel's checked
`*capture.ValueInterrogator` directly—the same live handle `live.Encounter.Field()`
provides during `Explore`—for checked dynamic writes (`Set`, `SetConvertible`,
`SetString`, `SetInt`, etc.), slice operations (`AsSlice().Clear()`,
`AppendZero()`), or struct interrogation (`AsStruct().Invoke(...)`):

```go
field, err := live.ResolveValue(job, &chart)
if err != nil {
    return fmt.Errorf("resolve job: %w", err)
}
if check := field.SetString("release"); !check.OK() {
    return fmt.Errorf("set job: %s", check.Why())
}
```

`ResolveValue` validates `marker` and `chart` with the same rules as
`ResolveField`, avoids copying a `ChartLocation` snapshot, and does not retain
`chart` or construct/copy values.

## Low-level resolution (`ChartLocation.Resolve`)

Drop down to `ChartLocation.Resolve` when a framework already holds a saved
`*sail.ChartLocation` rather than an `Occurrence`, or wants `logic.Check`
diagnostics directly.

`Resolve` requires a non-nil pointer directly to the exact recorded Chart root
type. A struct value, a nil pointer, a pointer to a pointer, or a distinct
defined type with the same fields is not that root. A Go type alias denotes
the same type. Resolution checks access to the field and returns a handle to
the actual field in the supplied instance, not a copy of the model token.

For example, suppose `job` is a Landmark selected during [navigation](navigation.md)
and its Chart property is declared as `Compile string`. A framework can use
the location to change the live string independently of any captured tag:

```go
location, check := job.ChartLocation()
if !check.OK() {
    return fmt.Errorf("locate job: %s", check.Why())
}
field, check := location.Resolve(&chart)
if !check.OK() {
    return fmt.Errorf("resolve job: %s", check.Why())
}
address, check := field.Address()
if !check.OK() {
    return fmt.Errorf("address job: %s", check.Why())
}
destination, ok := address.(*string)
if !ok {
    return fmt.Errorf("job field: expected *string, got %T", address)
}
*destination = "release"
```

`Address` exposes the address as `any`, so the framework checks the expected
type before writing. A resolved struct field can instead be examined through
the handle’s `AsStruct` operation. Any subsequent method invocation and its
policy belong to the framework.

Resolution does not allocate missing intermediate pointers and can fail when a
path is inaccessible. The location and model do not retain the instance, while
the resolved handle refers to its live storage. The framework owns the usual
Go lifetime and synchronization considerations. `live.ResolveField`,
`live.ResolveValue`, and `ChartLocation.Resolve` work on a single token at a
time; when a framework wants to walk a populated Legend alongside a live Chart
with typed narrowing and fail-fast errors, use
[live exploration](live-exploration.md).

[Previous: Navigate a populated Legend](navigation.md) · [Contents](readme.md) ·
[Next: Explore a live Chart](live-exploration.md)
