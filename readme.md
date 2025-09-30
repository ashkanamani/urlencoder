# urlencode

A simple command-line tool to percent-encode files.

Supports two modes:

- **Full**: encode every byte as `%XX`.
- **Partial**: leave `[0–9A–Z a–z]` unchanged, encode everything else.

## Build

```bash
go build -o urlencode
```
**usage**
```bash
./urlencode -file <path> (-full | -partial)
```
Options
-file string : input file to encode (required)
-full : encode every byte as %XX
-partial : leave [0-9A-Za-z] unchanged; encode everything else