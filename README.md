# strx

Small helpers for my Go projects. Zero external dependencies.

I just prefer reading `strx.IsBlank(x)` instead of writing `strings.TrimSpace(x) == ""` everywhere.

Yes, I know I can do all of this with the standard library, that's exactly what I'm using inside the functions xD.

I'll add more functions when I need them, change names if I don't like them and probably remove some of them too.

I usually say, make the repetitive easy to read, so what matters has room to stand out

## Install

```bash
go get github.com/EndikaRamos/strx
```

## Usage

```go
import "github.com/EndikaRamos/strx"
```

```go
strx.IsBlank(name)
strx.HasAnyEmpty(name, email, password)
strx.IsOneOf(status, 200, 201, 204)
strx.IsBetween(port, 1, 65535)
strx.ReplaceIfBlank(name, "anonymous")
strx.IsLike(filename, strx.MatchGlob, "*.jpg", "*.png")
```

Want to know what the other functions do? Just read the code, it's not that complicated.

It's a personal tool, if you find it useful, use it. If not, just don't.

## License

MIT