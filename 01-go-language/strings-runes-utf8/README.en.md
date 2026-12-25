# Strings, Runes, and UTF-8 (`strings-runes-utf8`)

> 🌐 **Language / Idioma:** [Español](README.md) | **English**

## 1. Definition and Why It Exists

In Go, a `string` is an **immutable sequence of arbitrary bytes** (a 2-word descriptor: byte pointer and byte length), conventionally encoded in **UTF-8**. Because UTF-8 is variable-width (1 to 4 bytes per Unicode code point, or `rune`), conflating **bytes** with **characters** causes corrupted truncation, broken length validation, and subtle memory leaks.

## 2. Mental Model and How It Works

In [main.go](main.go):
1. **`len(s)` vs `utf8.RuneCountInString(s)` (`textStats`):** for `"Café ☕"`, `len` returns `9` bytes (`'é'` takes 2 bytes, `'☕'` takes 3 bytes), whereas `RuneCountInString` counts `6` runes.
2. **Indexing `s[i]` vs iterating `for idx, r := range s` (`firstRunes`):** `s[i]` accesses **byte** `i`; by contrast, `for byteIndex, r := range s` decodes one full UTF-8 rune per step and advances `byteIndex` by that rune's byte width, letting you slice `text[:byteIndex]` cleanly on valid UTF-8 boundaries without allocating `[]rune(text)`.
3. **`strings.TrimSuffix` vs `strings.TrimRight` (`stripExtension`):** `TrimRight(s, cutset)` strips *every trailing rune present anywhere in the cutset* (`stripExtensionBad("catalogo.go", ".go")` yields `"catal"` because `'o'` and `'g'` belong to `".go"`). `TrimSuffix` removes only the exact trailing substring.
4. **Substring memory retention and `strings.Clone` (`extractPrefixDetached`):** a slice expression `large[:20]` shares the same underlying byte backing block as `large`; storing that short prefix in a long-lived cache prevents the GC from freeing a multi-megabyte original payload. `strings.Clone` copies only the prefix into independent memory.

## 3. Real-World Use Cases

- **Character-limit validation in multilingual APIs (`utf8.RuneCountInString`):** enforcing human-facing field limits (e.g., 120-character note titles in the [Notes REST API](../../11-web-development/notes-api/README.en.md)) without unfairly rejecting accented text, emoji, or CJK scripts compared to byte-based `len(s)`.
- **UTF-8 boundary-safe truncation (`for idx := range s`):** generating search snippets, audit summaries, or push notifications sliced cleanly on rune boundaries without splitting multibyte sequences into invalid UTF-8 replacement bytes (``).
- **Exact extension and suffix stripping (`strings.TrimSuffix`):** normalizing S3 object keys, `.tar.gz` filenames, or `.svc.cluster.local` DNS suffixes without accidentally stripping matching characters from the stem as `strings.TrimRight` would.
- **Detaching cached substrings from large payloads (`strings.Clone`):** caching short `tenant_id`s, country codes, or routing tokens parsed out of multi-megabyte JSON/log buffers so the Garbage Collector can immediately reclaim the original buffer.

## 4. Architectural Thinking and Trade-offs

- **Do not convert to `[]rune(s)` unnecessarily:** converting a `string` to `[]rune` allocates a fresh slice of 32-bit integers (`int32`) on the heap. Iterating with `for i, r := range s` decodes UTF-8 on the fly with `0` heap allocations.
- Validate untrusted external byte payloads with `utf8.ValidString` whenever your domain contract requires valid UTF-8 text.

## 5. Bad vs Good

```go
// BAD 1: truncating user text by byte index `s[:3]`, splitting a multibyte rune ('ñ').
bad := "piñata"[:3] // Produces invalid UTF-8 bytes (`utf8.ValidString(bad) == false`).

// BAD 2: using TrimRight thinking it removes a suffix.
badName := strings.TrimRight("catalogo.go", ".go") // Returns "catal" instead of "catalogo".

// GOOD: slice on rune boundaries via `range` + `strings.Clone`, and use `strings.TrimSuffix`.
goodName := strings.TrimSuffix("catalogo.go", ".go")
```

### Common Mistakes
- Enforcing form field limits with `len(title) <= 200`, unfairly rejecting text containing accents, emoji, or CJK characters.
- Retaining small substrings sliced out of large network/file buffers in long-lived maps without `strings.Clone`.

## 6. When to Use / When to Avoid

- **Use byte-level operations (`len`, `strings.IndexByte`):** when working with pure ASCII delimiters (`'/'`, `'='`, `':'`, `'\n'`), since no ASCII byte ever appears inside a multibyte UTF-8 sequence.
- **Use `range` / `unicode/utf8`:** whenever you need to count, validate, or slice human-facing Unicode code points.

## 7. Running and Testing

From the repository root:

```powershell
go run ./01-go-language/strings-runes-utf8
go test -v -cover ./01-go-language/strings-runes-utf8
```

Expected output:

```text
sample="Café ☕" bytes=9 runes=6 prefix="Café" file="catalogo"
```

## 8. Related Topics and Bibliographic References

- **Prerequisite:** [Control Flow](../control-flow/README.en.md).
- **Next step:** [Performance Experiments (strings)](../../06-performance/experiments/README.en.md) and [Notes REST API](../../11-web-development/notes-api/README.en.md).
- **Reference books ([catalog](../../references/books.en.md)):**
  - **Book 01 — *Learning Go***: Ch. 02 and Ch. 03 (*Strings, Runes and bytes manipulation*).
  - **Book 06 — *100 Go Mistakes***: Ch. 04 (*#36 Not understanding the concept of a rune, #37 Inaccurate string iteration, #38 Misusing trim functions, #41 Substrings and memory leaks*).
