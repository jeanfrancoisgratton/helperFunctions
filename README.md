# helperFunctions
---
<img src="./_images/helperFunctions_banner.png" alt="helperFunctions lib logo" height="384" width="1024" />

A personal Go utility library — a single source of truth for functions that keep appearing across my tools.

Current version: **v5.10.0**  
Module path: `github.com/jeanfrancoisgratton/helperFunctions/v5`

**IMPORTANT NOTE**

FILE IS A BIT OUTDATED

---

## Table of contents

- [Installation](#installation)
- [Package overview](#package-overview)
- [Root package — `helperFunctions`](#root-package--helperfunctions)
    - [Numeric formatting](#numeric-formatting)
    - [Byte-size conversion](#byte-size-conversion)
    - [String utilities](#string-utilities)
    - [Prompts](#prompts)
    - [Passwords and AES encryption](#passwords-and-aes-encryption)
    - [File encryption](#file-encryption)
- [`terminalfx`](#terminalfx)
    - [Terminal introspection and control](#terminal-introspection-and-control)
    - [Text alignment](#text-alignment)
    - [Text styles](#text-styles)
    - [ANSI colour wrappers](#ansi-colour-wrappers)
    - [Glyphs](#glyphs)
- [`logging`](#logging)
    - [Log levels](#log-levels)
    - [Initialization](#initialization)
    - [Emitting log lines](#emitting-log-lines)
    - [Level management](#level-management)
- [`prettyjson`](#prettyjson)
    - [Functions](#functions)
    - [Options](#options)
    - [Colour modes](#colour-modes)
    - [Styles](#styles)
- [`networking`](#networking)
- [`repomanagement`](#repomanagement)
- [`pager`](#pager)
    - [Entry point](#entry-point)
    - [Keybindings](#keybindings)
    - [Status bar](#status-bar)
- [Dependencies](#dependencies)
- [Changelog](#changelog)

---

## Installation

```bash
go get github.com/jeanfrancoisgratton/helperFunctions/v5
```

---

## Package overview

The library is organized as a root package plus several subpackages, each with a focused area of responsibility.

| Package | Import path | Responsibility |
|---|---|---|
| `helperFunctions` | `.../v5` | Miscellaneous utilities (number formatting, byte-size conversion, string reversal) |
| `terminalfx` | `.../v5/terminalfx` | Terminal size, clearing, horizontal rules, text alignment, text styles, ANSI colours (bright/dim), glyphs |
| `logging` | `.../v5/logging` | Levelled, structured logging to stdout or a file |
| `prettyjson` | `.../v5/prettyjson` | Colourized JSON pretty-printer (jq-style), with optional auto-paging via `pager` |
| `networking` | `.../v5/networking` | DNS/reverse-lookup helpers |
| `repomanagement` | `.../v5/repomanagement` | Parse Git remote URLs (HTTPS and SCP-style SSH) |
| `pager` | `.../v5/pager` | Terminal pager with sticky banner/footer (à la `more`) |

---

## Root package — `helperFunctions`

```go
import hf "github.com/jeanfrancoisgratton/helperFunctions/v5"
```

### Numeric formatting

```go
func SI(nombre interface{}) string
```

Formats any integer or float as a comma-separated SI string.

```go
hf.SI(1234567)   // → "1,234,567"
hf.SI(-9876543)  // → "-9,876,543"
hf.SI(3.14159)   // → "3"  (rounded to nearest integer)
```

Accepts `int`, `int8`–`int64`, `uint`–`uint64`, `float32`, `float64`.
Returns `"Invalid input"` for anything else.

### Byte-size conversion

```go
func BytesToUnit(bytes uint64, unit rune, decimals int) (float64, error)
```

Converts a byte count to megabytes (`'m'`/`'M'`), gigabytes (`'g'`/`'G'`), or terabytes (`'t'`/`'T'`), rounded to `decimals` decimal places. Returns an error for any other unit rune.

```go
mb, err := hf.BytesToUnit(1_500_000_000, 'G', 2)  // → 1.4, nil
tb, err := hf.BytesToUnit(2_199_023_255_552, 'T', 1) // → 2.0, nil
```

The result pairs naturally with `SI()` for human-readable output:

```go
gb, _ := hf.BytesToUnit(disk.Size, 'G', 2)
fmt.Printf("Disk: %s GB\n", hf.SI(gb))
```

### String utilities

```go
func ReverseString(s string) string
```

Returns the Unicode-safe reversal of `s`.

```go
hf.ReverseString("abcdef")  // → "fedcba"
```

### Prompts

```go
func GetStringValFromPrompt(prompt string) string
func GetIntValFromPrompt(prompt string) int
func GetBoolValFromPrompt(prompt string) bool
func GetStringSliceFromPrompt(prompt string) []string
func GetValueFromPrompt(prompt string) interface{}
```

Read a typed value from stdin after displaying `prompt`. `GetStringSliceFromPrompt` collects lines until the user submits an empty line. `GetValueFromPrompt` attempts to parse the input as `uint`, `int`, or `bool` in that order, falling back to `string`.

```go
name := hf.GetStringValFromPrompt("Enter your name: ")
age  := hf.GetIntValFromPrompt("Enter your age: ")
ok   := hf.GetBoolValFromPrompt("Proceed? [true/false]: ")
tags := hf.GetStringSliceFromPrompt("Enter tags (blank line to finish):")
```

### Passwords and AES encryption

```go
func GetPassword(prompt string, debugmode bool) string
func EncodeString(string2encode string, passphrase string) string
func DecodeString(encodedstring string, passphrase string) string
```

`GetPassword` reads a password without echoing it. If `debugmode` is `true` it falls back to a plain `GetStringValFromPrompt` (useful during development).

`EncodeString`/`DecodeString` use AES-256-CFB with a SHA-256-derived key.
`passphrase` can be any length; it is SHA-256-hashed internally to produce the 32-byte AES-256 key.

> **⚠ Deprecated — removal planned for v6.** `EncodeString`/`DecodeString` are unauthenticated (CFB has no integrity check) and use an unsalted SHA-256 hash for key derivation. Use [`EncryptString`/`DecryptString`](#authenticated-encryption-recommended-over-encodedecode) instead; they are not cross-compatible with these.

```go
pass    := hf.GetPassword("Password: ", false)
encoded := hf.EncodeString("s3cr3t", pass)
decoded := hf.DecodeString(encoded, pass)
```

### File encryption

```go
func EncodeFile(infile, outfile, passphrase string) error
func DecodeFile(infile, outfile, passphrase string) error
```

File-level counterparts to `EncodeString`/`DecodeString`. Both use the same AES-256-CFB cipher and SHA-256-derived key. The encrypted output is base64-encoded, so it is safe to store or transmit as plain text. The decrypted output is written with mode `0600`.

```go
err := hf.EncodeFile("secrets.json", "secrets.json.enc", pass)
err  = hf.DecodeFile("secrets.json.enc", "secrets.json", pass)
```

> **⚠ Deprecated — removal planned for v6.** `EncodeFile`/`DecodeFile` share the same CFB/unsalted-SHA-256 limitations as `EncodeString`/`DecodeString`. Use [`EncryptFile`/`DecryptFile`](#authenticated-encryption-recommended-over-encodedecode) instead; they are not cross-compatible with these.

### Authenticated encryption (recommended over Encode/Decode)

```go
func EncryptString(string2encrypt string, passphrase string) (string, error)
func DecryptString(encrypted string, passphrase string) (string, error)
func EncryptFile(infile, outfile, passphrase string) error
func DecryptFile(infile, outfile, passphrase string) error
```

`Encrypt*`/`Decrypt*` are a separate, authenticated scheme — not a drop-in replacement for `Encode*`/`Decode*`, and not interchangeable with it:

- **AES-256-GCM** instead of CFB: tampering with the ciphertext is detected — `Decrypt*` returns an error — instead of silently producing corrupted plaintext.
- **Argon2id** instead of a plain SHA-256 hash for key derivation, with a random salt generated per call. The same passphrase never derives the same key twice, and brute-forcing the passphrase is deliberately expensive (memory-hard), unlike a single SHA-256 pass.
- Output format is base64-encoded `salt || nonce || ciphertext+tag`, versus `Encode*`'s `IV || ciphertext`. `Decrypt*` will reject `Encode*`/`EncodeFile` output (and vice versa) rather than misinterpreting it.
- Errors are returned, not panicked — unlike `EncodeString`/`DecodeString`.

`Encode*`/`Decode*` are unchanged and still available; existing data encrypted with them keeps working with them. Prefer `Encrypt*`/`Decrypt*` for anything new.

```go
encrypted, err := hf.EncryptString("s3cr3t", pass)
plaintext, err := hf.DecryptString(encrypted, pass)

err = hf.EncryptFile("secrets.json", "secrets.json.enc", pass)
err = hf.DecryptFile("secrets.json.enc", "secrets.json", pass)
```

> **Note:** `outfile` is overwritten without prompting. The output file is created with permissions `0600` regardless of the source file's permissions.

---

## `terminalfx`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v5/terminalfx"
```

### Terminal introspection and control

```go
func GetTerminalSize() (cols int, rows int)
func ClearTTY()
func HorizontalLine(width int) string
```

`GetTerminalSize` queries the kernel via `TIOCGWINSZ`; returns `(0, 0)` on failure.  
`ClearTTY` sends ANSI escape sequences to clear the screen and home the cursor.  
`HorizontalLine` returns a rule made of `─` characters. A `width` of `0` uses the current terminal width (defaulting to 80 columns if the size cannot be determined); any other value is used as-is.

### Text alignment

```go
func Center(input string) string
func Left(input string) string
func Right(input string) string
```

Pads `input` so it appears centred, left-aligned, or right-aligned within the current terminal width (defaults to 80 columns if the size cannot be determined). Width is measured via [lipgloss](https://github.com/charmbracelet/lipgloss)'s ANSI-escape- and grapheme-aware string width, so already-colourized or non-ASCII input aligns correctly instead of counting escape-sequence bytes as columns.

### Text styles

```go
func Bold(sentence string) string
func Italic(sentence string) string
func Underline(sentence string) string
func Reverse(sentence string) string
func Blink(sentence string) string
func Strikethrough(sentence string) string
```

Wraps `sentence` with the corresponding SGR attribute. These compose with the colour wrappers below:

```go
terminalfx.Bold(terminalfx.Red("critical"))
```

> **Note:** `Blink` is spec-correct but many modern terminal emulators (iTerm2, Windows Terminal, and others) ignore or intentionally disable it.

### ANSI colour wrappers

Each colour has a **bright** variant and a **dim** (darker-shade) variant, built on [lipgloss](https://github.com/charmbracelet/lipgloss). The base eight ANSI colours use the terminal's native bright/normal intensity indices, so they degrade correctly on 16-colour terminals; colours with no ANSI equivalent use hand-picked truecolor hex pairs. All functions share the signature `func(input string) string`.

| Colour  | Bright       | Dim             |
|---------|--------------|-----------------|
| Red     | `Red`        | `DimRed`        |
| Green   | `Green`      | `DimGreen`      |
| Yellow  | `Yellow`     | `DimYellow`     |
| Blue    | `Blue`       | `DimBlue`       |
| Magenta | `Magenta`    | `DimMagenta`    |
| Cyan    | `Cyan`       | `DimCyan`       |
| White   | `White`      | `DimWhite`      |
| Brown   | `Brown`      | `DimBrown`      |
| Copper  | `Copper`     | `DimCopper`     |
| Bronze  | `Bronze`     | `DimBronze`     |
| Gold    | `Gold`       | `DimGold`       |
| Silver  | `Silver`     | `DimSilver`     |
| Gray    | `Gray`       | `DimGray`       |
| Orange  | `Orange`     | `DimOrange`     |

These are also used by `prettyjson.DefaultStyle` to colourize JSON tokens.

### Glyphs

Prepend a Unicode glyph to `sentence` and return the result. The sentence itself is always rendered in the default terminal colour.

| Function | Glyph | Semantic |
|---|---|---|
| `EuropeanStopSign(s)` | ⛔ | Hard stop |
| `AmericanStopSign(s)` | 🛑 | Hard stop |
| `BombSign(s, coloured)` | 💥 | Fatal error |
| `SkullBonesSign(s)` | ☠ | Fatal error |
| `EnabledSign(s)` | ✅ | Accepted / success |
| `ErrorSign(s)` | ❌ | Rejected / failure |
| `GreenGoSign(s)` | 🟢 | All clear |
| `InProgressSign(s)` | ⏳ | Task in progress |
| `WarningSign(s)` | ⚠ | Warning |
| `InfoSign(s)` | ℹ️ | Informational |
| `NoteSign(s)` | 💬 | Note / comment |
| `ScrollSign(s)` | 📜 | Document |
| `TipSign(s)` / `LightbulbSign(s)` | 💡 | Tip |
| `ThumbsUpSign(s)` | 👍 | Positive |
| `ThumbsDownSign(s)` | 👎 | Negative |
| `NotExistMathSign(s)` | ∄ | Does not exist |
| `ExistMathSign(s)` | ∃ | Exists |
| `NotIncludedInMathSign(s)` | ∉ | Not a member of |
| `IsIncludedInMathSign(s)` | ∈ | Member of |
| `DeltaSymbolMathSign(s)` | ∆ | Delta / change |

---

## `logging`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v5/logging"
```

A levelled logger that writes to stdout or a file.

### Log levels

```
None < Error < Info < Debug
```

`Userf` is outside the ladder: it fires whenever the level is anything other than `None`.

### Initialization

```go
func Init(path string, level LogLevel, opts LogInitOptions) error
func Close()
```

`path` of `""` or `"-"` routes output to stdout; any other value opens (or creates) a log file with mode `0640`. Calling `Init` again rotates to the new target.

```go
err := logging.Init("/var/log/mytool.log", logging.Info, logging.LogInitOptions{
    EntryPrefix:        "mytool",
    DisplayPID:         true,
    DisplayExecName:    true,
    DisplayCurrentUser: true,
})
defer logging.Close()
```

`LogInitOptions` fields:

| Field | Type | Description |
|---|---|---|
| `EntryPrefix` | `string` | Prepended to every log entry (wrapped in `<>`) |
| `UserHeader` | `string` | Header label used by `Userf` when none is supplied (default `[USER]`) |
| `DisplayCurrentUser` | `bool` | Append the OS username to each entry |
| `DisplayExecName` | `bool` | Append the executable name (`os.Args[0]`) |
| `DisplayPID` | `bool` | Append the process PID |

### Emitting log lines

```go
func Debugf(msg string, args ...any)
func Infof(msg string, args ...any)
func Errorf(msg string, args ...any)
func Userf(msg string, header string, args ...any)
```

All functions accept a `fmt.Sprintf`-style format string. `Userf` takes an optional `header` string; if empty, the `UserHeader` set in `Init` is used. The header is automatically bracketed if it is not already.

### Level management

```go
func SetLevel(l LogLevel)
func GetLevel() LogLevel
func Enabled(l LogLevel) bool
func ParseLevel(s string) LogLevel   // "none"|"error"|"info"|"debug" → LogLevel
```

```go
logging.SetLevel(logging.Debug)
logging.Debugf("cache miss for key %q", key)
logging.Infof("server started on :%d", port)
logging.Errorf("dial failed: %v", err)
logging.Userf("deploying %s", "release/v2", "BUILD")
```

Log line format:

```
2025-11-09 10:58:42 [INFO] <mytool> (alice) mytoolbin (PID 12345) server started on :8080
```

---

## `prettyjson`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v5/prettyjson"
```

Pretty-prints JSON with optional ANSI colourization, à la `jq`.

### Functions

```go
func Print(payload []byte, opts ...Option) error
func SPrint(payload []byte, opts ...Option) (string, error)
func Format(payload []byte, opts ...Option) ([]byte, error)
```

`Print` writes to stdout by default. `SPrint` returns a string. `Format` returns bytes.

### Options

| Option constructor | Effect |
|---|---|
| `WithWriter(w io.Writer)` | Redirect output |
| `WithIndent(s string)` | Indentation string (default: two spaces) |
| `WithSortKeys(b bool)` | Sort object keys (default: `true`) |
| `WithColorMode(m ColorMode)` | `ColorAuto` (default) / `ColorAlways` / `ColorNever` |
| `WithStyle(s Style)` | Override the colour style |
| `WithPaging(b bool)` | Route through `pager` when the output overflows the screen (default: `false`) |

### Colour modes

`ColorAuto` (the default) enables colour only when the writer is a real TTY. Use `ColorAlways` to force ANSI codes into a captured string, or `ColorNever` to disable them entirely.

### Paging

`WithPaging(true)` lets `Print` decide, on its own, whether the rendered JSON needs a pager — no TTY checks or line-counting in the calling program:

```go
prettyjson.Print(data, prettyjson.WithPaging(true))
```

This is only ever a hint, honored solely by `Print` (not `SPrint`/`Format`, which just return text). It's silently ignored — falling back to normal `Print` behavior — unless *all* of the following hold:

- the output writer is the default (`os.Stdout`); a custom `WithWriter` always wins and disables paging, since `pager.Page` can only write to the real terminal, not an arbitrary `io.Writer`
- the process is attached to a terminal on both stdin and stdout (`terminalfx.Interactive()`)
- the rendered content is actually taller than the terminal

When paging kicks in, colour is forced on internally (as if `ColorAlways` had been passed) regardless of `ColorAuto`'s usual writer-based detection, since the real destination is a terminal even though rendering happens into a buffer first. An explicit `WithColorMode(ColorNever)` is still respected. If `pager.Page` itself fails for any reason, `Print` falls back to printing that same already-rendered text straight to stdout rather than returning an error — paging is best-effort.

### Styles

```go
prettyjson.DefaultStyle()  // Blue keys, Green strings, Yellow numbers/bools, Red null, White punctuation
prettyjson.PlainStyle()    // No colour at all
```

You can also build a custom `Style`:

```go
custom := prettyjson.Style{
    Key:    terminalfx.Yellow,
    String: terminalfx.Green,
}
prettyjson.Print(data, prettyjson.WithStyle(custom))
```

### Example

```go
data := []byte(`{"name":"alice","age":30,"active":true}`)
prettyjson.Print(data)
// with default style and a TTY:
// {
//   "active": true,
//   "age": 30,
//   "name": "alice"
// }

s, _ := prettyjson.SPrint(data, prettyjson.WithColorMode(prettyjson.ColorNever))
fmt.Println(s)
```

---

## `networking`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v5/networking"
```

DNS utility functions built on the system resolver and `golang.org/x/net/publicsuffix`.

```go
func ReverseLookupIP(ip string) ([]string, error)
func GetDomainFromIP(ip string) (fqdn string, tld string, err error)
func GetDomainFromHostname(hostname string) (tld string, err error)
```

`ReverseLookupIP` returns all PTR records for an IP address (trailing dots stripped).

`GetDomainFromIP` calls `ReverseLookupIP` and then extracts the effective TLD+1 (i.e. the registrable domain) from the first PTR record. Returns both the full hostname and the registrable domain.

`GetDomainFromHostname` extracts the registrable domain directly from a hostname string, without a DNS lookup.

```go
names, err := networking.ReverseLookupIP("8.8.8.8")
// names → ["dns.google"]

fqdn, tld, err := networking.GetDomainFromIP("8.8.8.8")
// fqdn → "dns.google", tld → "google.com"

tld, err := networking.GetDomainFromHostname("mail.example.co.uk")
// tld → "example.co.uk"
```

---

## `repomanagement`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v5/repomanagement"
```

Parses Git remote URLs — both standard HTTPS and SCP-style SSH — into a structured form.

```go
func ExtractRepoInfo(raw string) (RepoInfo, error)
```

`RepoInfo` fields:

| Field | Example | Description |
|---|---|---|
| `Scheme` | `"https"`, `"ssh"` | URL scheme |
| `Host` | `"github.com"` | Hostname |
| `Port` | `"2222"` | Port, if explicitly present (otherwise empty) |
| `TopLevelOwner` | `"myorg"` | First path segment (top-level group or username) |
| `FullOwnerPath` | `"myorg/subgroup"` | All path segments except the repository name |
| `Repo` | `"myrepo"` | Repository name (`.git` suffix stripped) |
| `RawURL` | — | The original input string |

```go
// HTTPS
info, _ := repomanagement.ExtractRepoInfo("https://github.com/myorg/subgroup/myrepo.git")
// info.Host          → "github.com"
// info.FullOwnerPath → "myorg/subgroup"
// info.Repo          → "myrepo"

// SCP-style SSH
info, _ = repomanagement.ExtractRepoInfo("git@gitlab.com:myorg/myrepo.git")
// info.Scheme → "ssh"
// info.Host   → "gitlab.com"
// info.Repo   → "myrepo"
```

---

## `pager`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v5/pager"
```

A terminal pager similar to `more`, with optional sticky banner and footer lines.

### Entry point

```go
func Page(lines []string, bannerSize, footerSize int) error
```

`lines` is the complete content to page through, banner and footer included:

- The first `bannerSize` lines are the **sticky banner** — they are reprinted at the top of every page.
- The last `footerSize` lines are the **sticky footer** — reprinted at the bottom of every page.
- Everything in between is the **scrollable content window**.

If `bannerSize + footerSize >= terminal height`, both values are silently ignored and all lines are treated as scrollable content. Negative values are clamped to zero.

Lines wider than the terminal are hard-wrapped so the pagination math (page size, status bar counts) stays accurate on narrow terminals. Widths are measured in terminal cells: ANSI escape sequences (colours) take no room and are never cut, wide characters count as two, and a colour active where a line is cut is carried over to the next piece. On Unix-likes, resizing the terminal mid-session (`SIGWINCH`) re-measures and re-wraps immediately, without waiting for a keystroke; on Windows, where no such signal exists, the new size is picked up on the next keystroke.

`Page` switches stdin to raw mode for the duration of the call and restores it before returning, whether it exits normally or because of an error.

### Keybindings

| Key | Action |
|---|---|
| `Space` | Advance one full page |
| `Enter` | Advance one line |
| `Ctrl+U` | Go back one full page |
| `Ctrl+G` | Show current line position in the status bar; the key that dismisses it is then handled normally (e.g. `Ctrl+G`, `Q` quits right away) |
| `Q` / `q` | Quit and clear the screen |

This is intentionally a minimal `more`-like binding set — no arrow keys, Page Up/Down, or Home/End. Worth revisiting if a use case needs them, but not planned for now.

### Status bar

While paging:
```
-- More -- [42/200]  Space=▶page  Enter=▶line  ^U=◀page  ^G=pos  Q=quit
```

At the end of content:
```
(END) [200/200]  Q to quit
```

After `Ctrl+G`:
```
[Line 42/200]  -- press any key --
```

### Example

```go
import (
    "strings"
    "github.com/jeanfrancoisgratton/helperFunctions/v5/pager"
)

// Assume `report` is a multi-line string.
// First 3 lines: title/header block (sticky banner)
// Last 1 line:   legend or key-binding reminder (sticky footer)
lines := strings.Split(report, "\n")

if err := pager.Page(lines, 3, 1); err != nil {
    log.Fatal(err)
}
```

```go
// No sticky regions — plain pager
if err := pager.Page(lines, 0, 0); err != nil {
    log.Fatal(err)
}
```

---

## Dependencies

| Module | Used by |
|---|---|
| `charm.land/lipgloss/v2` | `terminalfx` (ANSI colour, text styles, alignment) |
| `golang.org/x/crypto` | `EncryptString`/`EncryptFile` (Argon2id key derivation) |
| `golang.org/x/net` | `networking` (public suffix list) |
| `golang.org/x/term` | `terminalfx`/`prettyjson` (TTY detection), `pager` (raw mode) |

---

## Changelog

See [CHANGELOG.md](CHANGELOG.md).