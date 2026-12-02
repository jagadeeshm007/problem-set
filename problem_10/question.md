# Problem 10 — Struct Validator with Reflection

**Day 5 · Medium-Hard · ~1h30m**

## Story
Every HTTP handler in your company starts with 30 lines of `if req.Name == "" {...}`.
Build a small version of the popular `go-playground/validator`: declare the rules once in struct
tags, then call `validate.Struct(req)`.

```go
type SignupRequest struct {
    Email string `validate:"required,email"`
    Age   int    `validate:"min=18"`
}
if err := validate.Struct(req); err != nil { ... }
```

## Rules — `src/validate.go`
Tag = comma-separated rules, checked in order. **Report only the first failing rule per field.**

| Rule | string | ints / uints / floats | slice / array / map |
|---|---|---|---|
| `required` | value is not the zero value (`reflect.Value.IsZero`) | ← | ← |
| `min=N`, `max=N` | length in **runes** | numeric value (inclusive) | `Len()` |
| `email` | exactly one `@`, non-empty local part, domain has a `.` with text on both sides | bad tag | bad tag |
| `oneof=a\|b\|c` | value equals one of the options | bad tag | bad tag |

- **Optional by default**: if a field is the zero value and has no `required`, skip its other rules.
- **Recursion**: nested structs, non-nil pointers to structs, and slices of structs (or of struct pointers)
  are validated too. Field paths: `Address.City`, `Items[3].SKU`. Nil pointers are skipped.
- Unexported fields are skipped (reflection can't read them anyway: try it and see the panic).
- Malformed tags (unknown rule, `min=abc`, `min` on a bool, `oneof=` with no options) → error wrapping `ErrBadTag`.
- Not a struct / nil pointer → error wrapping `ErrNotStruct`.
- Results: `nil`, or `Errors` (a `[]FieldError` that implements `error`) in field declaration order.

## Go concepts you'll use
**`reflect`**: `TypeOf`/`ValueOf`, `Kind`, `Elem`, `NumField`, `Field(i)`, `StructField.Tag.Get`,
`IsExported`, `IsZero`, `Len`, `Int`/`Uint`/`Float`/`String` · struct tags · `strings.Split` / `Cut` ·
`strconv.ParseFloat` · `utf8.RuneCountInString` · a slice type implementing `error` · `errors.As` ·
recursion with a path prefix

<details><summary>Hint 1 — unwrap the input</summary>

```go
rv := reflect.ValueOf(v)
if rv.Kind() == reflect.Pointer { if rv.IsNil() {...}; rv = rv.Elem() }
if rv.Kind() != reflect.Struct { return ErrNotStruct }
```
`reflect.ValueOf(nil)` returns an invalid Value whose Kind() is `reflect.Invalid`.
</details>

<details><summary>Hint 2 — structure</summary>

`func (c *checker) walk(rv reflect.Value, path string)` loops over fields, checks the tag rules,
then recurses into struct / pointer / slice-of-struct fields. Gather `FieldError`s in the checker and
return the first `ErrBadTag` error you hit.
</details>

<details><summary>Hint 3 — one comparison helper</summary>

Reduce every kind to a float64 "size": `len` for strings (runes) / slices / maps / arrays, the value for numbers.
Then `min`/`max` become a single comparison. Unsupported kind → bad tag.
</details>

## Stretch goals
- `make bench P=10`: parsing the tags on every call is wasteful. Cache the parsed rules per
  `reflect.Type` in a `sync.Map`. How much faster is it?
- Use the field's `json` tag name in the error path (`"email"` instead of `"Email"`) so API clients understand it.
- Custom rules: `validate.Register("uuid", func(reflect.Value) bool)`.
