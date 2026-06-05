# unitconv

A fast, zero-dependency CLI tool to convert between computer storage units — written in Go.

## Installation

```bash
git clone https://github.com/NightyBlazy/unitconv.git
cd unitconv
go build -o unitconv ./cmd
```

Or install directly:

```bash
go install github.com/NightyBlazy/unitconv/cmd@latest
```

---

## Usage

```
unitconv <value> <from> <to>    Convert between two specific units
unitconv <value> <from>         Convert to all units at once
unitconv list                   List all supported units
unitconv version                Show version
```

---

## Examples

```bash
# Convert 1 GB to MB
$ unitconv 1 GB MB
1 GB  =  1000 MB

# Convert 1024 MiB to GiB
$ unitconv 1024 MiB GiB
1024 MiB  =  1 GiB

# Convert 8 bits to bytes
$ unitconv 8 b B
8 b  =  1 B

# Convert 500 MB to everything
$ unitconv 500 MB
Converting 500 MB (Megabyte):

  b      Bit          4000000000
  B      Byte         500000000
  KB     Kilobyte     500000
  MB     Megabyte     500
  ...

# List all units
$ unitconv list
```

---

## Supported Units

| Input | Name       | Standard |
|-------|------------|----------|
| `b`   | Bit        | —        |
| `B`   | Byte       | —        |
| `KB`  | Kilobyte   | SI       |
| `MB`  | Megabyte   | SI       |
| `GB`  | Gigabyte   | SI       |
| `TB`  | Terabyte   | SI       |
| `PB`  | Petabyte   | SI       |
| `EB`  | Exabyte    | SI       |
| `KiB` | Kibibyte   | IEC      |
| `MiB` | Mebibyte   | IEC      |
| `GiB` | Gibibyte   | IEC      |
| `TiB` | Tebibyte   | IEC      |
| `PiB` | Pebibyte   | IEC      |
| `EiB` | Exbibyte   | IEC      |

Unit matching is case-insensitive. Full names like `gigabyte`, `mebibyte` also work.

---

## Project Structure

```
unitconv/
├── cmd/
│   └── main.go          # CLI entry point
├── converter/
│   ├── converter.go     # Core conversion logic
│   └── converter_test.go
├── go.mod
└── README.md
```

## License

MIT
