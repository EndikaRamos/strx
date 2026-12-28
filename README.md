# strx

Small helpers to reduce visual noise and make code easier to read. Personal tool, zero dependencies.

## Note

I built this mainly for my own Go projects because I prefer reading `strx.IsBlank(x)` over repeating `strings.TrimSpace(x) == ""` across thousands of files.

If you prefer strict stdlib-only Go, this package isn't for you — feel free to skip it.

## Install

```bash
go get github.com/EndikaRamos/strx
```

## Usage

```go
if strx.IsBlank(req.Email) {
	return ErrEmailRequired
}

name := strx.DefaultIfBlank(req.DisplayName, "anonymous")
```

## What's inside

* `IsEmpty(s)` — `s == ""`
* `IsBlank(s)` — `strings.TrimSpace(s) == ""`
* `DefaultIfBlank(s, fallback)` — returns `fallback` when `IsBlank(s)` is true

Zero external dependencies, no global state, no panics.

## License

MIT
