# helperFunctions
---
<img src="./_images/helperFunctions_banner.png" alt="helperFunctions lib logo" height="384" width="1024" />

A personal Go utility library — a single source of truth for functions that keep appearing across my tools.

Current version: **v6.0.1**  
Module path: `github.com/jeanfrancoisgratton/helperFunctions/v6`  
Requires Go 1.27.1 or later.

> **Upgrading from v5?** v6 is a breaking release: passwords and cryptography moved to their own subpackages. See [Migrating from v5](#migrating-from-v5).

---

## Table of contents

- [Installation](#installation)
- [Migrating from v5](#migrating-from-v5)
- [Package overview](#package-overview)
- [Root package — `helperFunctions`](#root-package--helperfunctions)
    - [Numeric formatting](#numeric-formatting)
    - [Byte-size conversion](#byte-size-conversion)
    - [String utilities](#string-utilities)
    - [Prompts](#prompts)
- [`password`](#password)
    - [Reading a password](#reading-a-password)
    - [Policies and profiles](#policies-and-profiles)
    - [Retries and error messages](#retries-and-error-messages)
    - [Validating an existing password](#validating-an-existing-password)
    - [Explaining a policy to your users](#explaining-a-policy-to-your-users)
    - [JSON configuration](#json-configuration)
- [`crypto`](#crypto)
    - [Authenticated encryption](#authenticated-encryption)
    - [Random strings, passwords and "UUIDs"](#random-strings-passwords-and-uuids)
- [`filesystemfx`](#filesystemfx)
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
    - [Paging](#paging)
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
go get github.com/jeanfrancoisgratton/helperFunctions/v6
```

---

## Migrating from v5

Update your import paths from `.../v5` to `.../v6`, then apply the following moves. Nothing was silently re-purposed: every removed or relocated symbol fails to compile, so the compiler will find what is left.

| v5 | v6 |
|---|---|
| `hf.GetPassword(prompt, debug) string` | `password.GetPassword(prompt, debug) (string, error)` — now returns an error |
| `hf.GetConfirmedPassword(...)` | `password.GetPasswordWithOptions(prompt, debug, opts)` with `Confirm: true` |
| `hf.EncryptString` / `DecryptString` | `crypto.EncryptString` / `crypto.DecryptString` |
| `hf.EncryptFile` / `DecryptFile` | `crypto.EncryptFile` / `crypto.DecryptFile` |
| `hf.GenerateUUIDorPassword` | `crypto.GenerateUUIDorPassword` |
| `hf.EncodeString` / `DecodeString` | **removed** — use `crypto.EncryptString` / `crypto.DecryptString` |
| `hf.EncodeFile` / `DecodeFile` | **removed** — use `crypto.EncryptFile` / `crypto.DecryptFile` |

```go
import (
    hf       "github.com/jeanfrancoisgratton/helperFunctions/v6"
    "github.com/jeanfrancoisgratton/helperFunctions/v6/crypto"
    "github.com/jeanfrancoisgratton/helperFunctions/v6/password"
)
```

> **⚠ Data encrypted with `EncodeString`/`EncodeFile` cannot be read by `Decrypt*`.** The two schemes use different ciphers, key derivation and formats. Decrypt such data with a v5 release *before* upgrading, then re-encrypt it with `crypto.Encrypt*`.

---

## Package overview

The library is organized as a root package plus several subpackages, each with a focused area of responsibility.

| Package | Import path | Responsibility |
|---|---|---|
| `helperFunctions` | `.../v6` | Miscellaneous utilities (number formatting, byte-size conversion, string reversal, typed prompts) |
| `password` | `.../v6/password` | Hidden password input, with optional confirmation, complexity policies, retries, and plain-English policy descriptions |
| `crypto` | `.../v6/crypto` | AES-256-GCM / Argon2id string and file encryption, random string and password generation |
| `filesystemfx` | `.../v6/filesystemfx` | Filesystem helpers (writable-directory check) |
| `terminalfx` | `.../v6/terminalfx` | Terminal size, clearing, horizontal rules, text alignment, text styles, ANSI colours (bright/dim), glyphs |
| `logging` | `.../v6/logging` | Levelled, structured logging to stdout or a file |
| `prettyjson` | `.../v6/prettyjson` | Colourized JSON pretty-printer (jq-style), with optional auto-paging via `pager` |
| `networking` | `.../v6/networking` | DNS/reverse-lookup helpers |
| `repomanagement` | `.../v6/repomanagement` | Parse Git remote URLs (HTTPS and SCP-style SSH) |
| `pager` | `.../v6/pager` | Terminal pager with sticky banner/footer (à la `more`) |

---

## Root package — `helperFunctions`

```go
import hf "github.com/jeanfrancoisgratton/helperFunctions/v6"
```

### Numeric formatting

```go
func SI(n any) string
```

Formats a number as a comma-grouped string. Negative numbers and fractional parts are preserved; only the integer part is grouped.

```go
hf.SI(1234567)    // → "1,234,567"
hf.SI(-9876543)   // → "-9,876,543"
hf.SI(1234567.5)  // → "1,234,567.5"
hf.SI("1234567")  // → "1,234,567"
```

Accepts `string`, `int`, `int8`–`int64`, `uint`–`uint64`, `float32` and `float64`. Any other type is rendered with `%v` and returned ungrouped.

### Byte-size conversion

```go
func BytesToUnit(bytes uint64, unit rune, decimals int) (string, error)
```

Converts a byte count to megabytes (`'m'`/`'M'`), gigabytes (`'g'`/`'G'`) or terabytes (`'t'`/`'T'`) and returns it as a string with **exactly** `decimals` decimal places (trailing zeros are kept). Units are binary: 1 MB = 2²⁰ bytes, 1 GB = 2³⁰, 1 TB = 2⁴⁰. Returns an error for an unknown unit or a negative `decimals`.

```go
s, err := hf.BytesToUnit(1_234_567_890, 'g', 3)  // → "1.150", nil
s, err  = hf.BytesToUnit(1_234_567_890, 'g', 2)  // → "1.15", nil
s, err  = hf.BytesToUnit(1<<40, 't', 1)          // → "1.0", nil
```

The result is a string, which `SI()` accepts directly:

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

For password input, see [`password`](#password) — these prompts echo what is typed.

---

## `password`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v6/password"
```

### Reading a password

```go
func GetPassword(prompt string, debugmode bool) (string, error)
func GetPasswordWithOptions(prompt string, debugmode bool, opts GetPasswordOptions) (string, error)
```

`GetPassword` reads a password from the terminal without echoing it, and restores the terminal state if the process is interrupted (`SIGINT`/`SIGTERM`) while waiting. If `debugmode` is `true`, the terminal is bypassed and the password is read **in cleartext** through a regular prompt, which is handy during development and in tests. It returns an error if the terminal cannot be read — for instance when stdin is not a terminal.

`GetPasswordWithOptions` wraps `GetPassword` and enforces what `opts` describes: a complexity policy, a number of retries and, optionally, a confirmation. With `Confirm: true`, the password is requested a second time (`Confirm (retype the same input):`) and both entries must match. The confirmation is only requested once the first entry satisfies the policy.

```go
pass, err := password.GetPassword("Password: ", false)

pass, err = password.GetPasswordWithOptions("New password: ", false, password.GetPasswordOptions{
    Profile: password.PasswordStandard,
    Confirm: true,
    Retries: 2,
})
```

On success these functions return the password and a `nil` error. On failure the returned password is always empty.

### Policies and profiles

```go
type GetPasswordOptions struct {
    Retries            uint
    Confirm            bool
    ErrorMessage       string
    Profile            PasswordProfile
    PasswordComplexity PasswordComplexityOptions
}

type PasswordComplexityOptions struct {
    MinimumLength, MaximumLength       uint
    MinimumLowerCase, MaximumLowerCase uint
    MinimumUpperCase, MaximumUpperCase uint
    MinimumDigits, MaximumDigits       uint
    MinimumSpecialChars, MaximumSpecialChars uint
}
```

A zero value disables the corresponding constraint, so a zero-valued `PasswordComplexityOptions` (and `PasswordNone`) enforces nothing.

Built-in profiles are available as `PasswordProfile` constants:

| Profile | Name in JSON | Minimum length | Lower / Upper / Digits / Special |
|---|---|---|---|
| `PasswordNone` | `none` | — | — |
| `PasswordBasic` | `basic` | 8 | — |
| `PasswordStandard` | `standard` | 12 | 1 each |
| `PasswordStrong` | `strong` | 16 | 2 each |
| `PasswordVeryStrong` | `very_strong` | 20 | 2 each |

These are sensible defaults, not an externally mandated standard. `GetPasswordProfile(p)` returns a fresh copy of a profile's policy that you can freely modify:

```go
policy, err := password.GetPasswordProfile(password.PasswordStrong)
policy.MaximumLength = 64
```

**Precedence:** if `PasswordComplexity` is non-empty it is used and `Profile` is ignored; otherwise `Profile` applies; with neither set, nothing is enforced. A contradictory policy (for example `MinimumLength` greater than `MaximumLength`) is rejected with an error *before* the user is prompted.

### Retries and error messages

`Retries` is the number of **additional** attempts after the first one, so `Retries: 2` allows three attempts in total. When an attempt fails, the reason is printed to stdout and the user is prompted again until the retries are used up, at which point the last error is returned.

Set `ErrorMessage` to print your own text instead of the technical reason (`password requires at least 2 digits (found 1)`) after each failed attempt.

With `Confirm: true`, a confirmation mismatch consumes one retry, just like a policy violation: `Retries: 1` allows two complete attempts, each made of an entry and its confirmation.

A failure to *read* the input (stdin closed, terminal error) is a different matter: it is returned immediately, wrapped, and neither retried nor reported as a policy violation.

### Validating an existing password

```go
func ValidatePassword(password string, opts PasswordComplexityOptions) error
```

Checks `password` against `opts`, independently of any prompting. Length is counted in Unicode code points (runes). Lowercase, uppercase and digits follow Go's `unicode` classifications; a *special* character is any Unicode punctuation or symbol (whitespace is not special).

```go
err := password.ValidatePassword("Été2🙂", password.PasswordComplexityOptions{
    MinimumLength:       5,
    MinimumSpecialChars: 1,
})  // → nil
```

### Explaining a policy to your users

```go
func ExplainPasswordComplexity(complexityOpts PasswordComplexityOptions) []string
```

Describes a policy in plain English, so that a tool can tell its users what is expected of their password *before* asking for it. The result holds one self-contained sentence per enabled constraint, without a trailing period, in a fixed order: length, lowercase letters, uppercase letters, digits, special characters. Disabled (zero) constraints are not mentioned, and a policy that enforces nothing yields an empty, non-nil slice, so `len()` tells you whether a heading is worth printing.

```go
policy, _ := password.GetPasswordProfile(password.PasswordStandard)

fmt.Println("Your password:")
for _, rule := range password.ExplainPasswordComplexity(policy) {
    fmt.Println(" -", rule)
}
```

```
Your password:
 - Must be at least 12 characters long
 - Must contain at least 1 lowercase letter
 - Must contain at least 1 uppercase letter
 - Must contain at least 1 digit
 - Must contain at least 1 special character (punctuation or symbol)
```

When both bounds are set, they are merged into a single sentence (`Must contain between 2 and 4 digits`, `Must be exactly 10 characters long`). The policy is described, not validated: a contradictory one (a minimum above its maximum) is reported as two separate rules. Policy errors are caught by `ValidatePassword()` and `GetPasswordWithOptions()`.

The sentences are in English.

### JSON configuration

`GetPasswordOptions`, `PasswordComplexityOptions` and `PasswordProfile` all round-trip through JSON, so a policy can live in a configuration file. Profiles are encoded by name (case-insensitive when decoding), not by their integer value:

```json
{
  "retries": 2,
  "confirm": true,
  "error_message": "That password is too weak, try again.",
  "profile": "strong",
  "password_complexity": {
    "minimum_length": 18,
    "minimum_digits": 2
  }
}
```

Here `password_complexity` is non-empty, so it wins over `"profile": "strong"`.

---

## `crypto`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v6/crypto"
```

### Authenticated encryption

```go
func EncryptString(string2encrypt string, passphrase string) (string, error)
func DecryptString(encrypted string, passphrase string) (string, error)
func EncryptFile(infile, outfile, passphrase string) error
func DecryptFile(infile, outfile, passphrase string) error
```

- **AES-256-GCM:** tampering with the ciphertext is detected — `Decrypt*` returns an error — instead of silently producing corrupted plaintext. A wrong passphrase is detected the same way.
- **Argon2id** key derivation with a random per-call salt. The same passphrase never derives the same key twice, and brute-forcing it is deliberately expensive (memory-hard).
- The output is base64-encoded `salt || nonce || ciphertext+tag`, safe to store or transmit as plain text.
- Errors are returned, never panicked.

```go
encrypted, err := crypto.EncryptString("s3cr3t", pass)
plaintext, err := crypto.DecryptString(encrypted, pass)

err = crypto.EncryptFile("secrets.json", "secrets.json.enc", pass)
err = crypto.DecryptFile("secrets.json.enc", "secrets.json", pass)
```

> **Note:** `outfile` is overwritten without prompting, and is always created with permissions `0600` regardless of the source file's permissions. If decryption fails, no output file is written.

> **v6 note:** the former `EncodeString`/`DecodeString`/`EncodeFile`/`DecodeFile` (AES-256-CFB, unsalted SHA-256) were removed. Their output is not readable by these functions; see [Migrating from v5](#migrating-from-v5).

### Random strings, passwords and "UUIDs"

```go
func GenerateUUIDorPassword(length int, hexOnly, allowSpecialChars bool) (string, error)
```

Returns a random string of exactly `length` characters, drawn from `crypto/rand`:

| `hexOnly` | `allowSpecialChars` | Characters drawn from |
|---|---|---|
| `false` | `false` | `a–z`, `A–Z`, `0–9` |
| `true` | `false` | `0–9`, `a–f` (lowercase hexadecimal) |
| `false` | `true` | alphanumerics plus ``!@#$%^&*()-_=+[]{};:,.<>?/|~`` |
| `true` | `true` | treated as both `false` (alphanumerics) |

A `length` of zero or less returns an empty string and a `nil` error.

```go
password, _ := crypto.GenerateUUIDorPassword(24, false, true)
token, _    := crypto.GenerateUUIDorPassword(32, true, false)
```

> **Note:** despite the name, the "UUID" mode is simply a random lowercase hexadecimal string. It carries no dashes and no version or variant bits, so it is **not** an RFC 4122 UUID.

---

## `filesystemfx`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v6/filesystemfx"
```

```go
func EnsureWritableDir(dir string) error
```

Makes sure `dir` exists (creating it, with mode `0755` and any missing parents, if needed) and that the current user can write to it, by creating and immediately removing a temporary probe file. Returns `nil` on success, or the underlying error otherwise.

```go
if err := filesystemfx.EnsureWritableDir("/var/lib/mytool"); err != nil {
    log.Fatalf("cannot use state directory: %v", err)
}
```

---

## `terminalfx`

```go
import "github.com/jeanfrancoisgratton/helperFunctions/v6/terminalfx"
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
import "github.com/jeanfrancoisgratton/helperFunctions/v6/logging"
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
import "github.com/jeanfrancoisgratton/helperFunctions/v6/prettyjson"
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
import "github.com/jeanfrancoisgratton/helperFunctions/v6/networking"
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
import "github.com/jeanfrancoisgratton/helperFunctions/v6/repomanagement"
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
import "github.com/jeanfrancoisgratton/helperFunctions/v6/pager"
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
    "github.com/jeanfrancoisgratton/helperFunctions/v6/pager"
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
| `github.com/charmbracelet/x/ansi` | `pager` (ANSI-aware line wrapping) |
| `golang.org/x/crypto` | `crypto` (Argon2id key derivation) |
| `golang.org/x/net` | `networking` (public suffix list) |
| `golang.org/x/term` | `password` (hidden input), `terminalfx`/`prettyjson` (TTY detection), `pager` (raw mode) |

---

## Changelog

See [CHANGELOG.md](CHANGELOG.md).
