// Package converter provides unit conversion logic for computer storage units.
package converter

import (
	"fmt"
	"math"
	"strings"
)

// Unit represents a storage unit with its name and byte multiplier.
type Unit struct {
	Name       string
	Abbreviation string
	Bytes      float64
}

// All supported units (base-2 IEC and base-10 SI).
var Units = map[string]Unit{
	// Base-2 (IEC)
	"b":   {"Bit",       "b",   0.125},
	"b8":  {"Byte",      "B",   1},
	"kib": {"Kibibyte",  "KiB", math.Pow(2, 10)},
	"mib": {"Mebibyte",  "MiB", math.Pow(2, 20)},
	"gib": {"Gibibyte",  "GiB", math.Pow(2, 30)},
	"tib": {"Tebibyte",  "TiB", math.Pow(2, 40)},
	"pib": {"Pebibyte",  "PiB", math.Pow(2, 50)},
	"eib": {"Exbibyte",  "EiB", math.Pow(2, 60)},

	// Base-10 (SI)
	"kb":  {"Kilobyte",  "KB",  1e3},
	"mb":  {"Megabyte",  "MB",  1e6},
	"gb":  {"Gigabyte",  "GB",  1e9},
	"tb":  {"Terabyte",  "TB",  1e12},
	"pb":  {"Petabyte",  "PB",  1e15},
	"eb":  {"Exabyte",   "EB",  1e18},
}

// Aliases maps common shorthand inputs to canonical keys.
var Aliases = map[string]string{
	"byte":     "b8",
	"bytes":    "b8",
	"bit":      "b",
	"bits":     "b",
	"kilobyte": "kb",
	"megabyte": "mb",
	"gigabyte": "gb",
	"terabyte": "tb",
	"petabyte": "pb",
	"exabyte":  "eb",
	"kibibyte": "kib",
	"mebibyte": "mib",
	"gibibyte": "gib",
	"tebibyte": "tib",
	"pebibyte": "pib",
	"exbibyte": "eib",
	// Allow "B" as byte
	"b_upper":  "b8",
}

// Resolve maps a user-provided unit string to a canonical key.
func Resolve(s string) (Unit, error) {
	key := strings.ToLower(strings.TrimSpace(s))

	// Special-case: uppercase B → Byte, lowercase b → Bit
	if s == "B" {
		key = "b8"
	}

	if alias, ok := Aliases[key]; ok {
		key = alias
	}

	u, ok := Units[key]
	if !ok {
		return Unit{}, fmt.Errorf("unknown unit %q — run 'unitconv list' to see all units", s)
	}
	return u, nil
}

// Convert converts value from src unit to dst unit.
func Convert(value float64, src, dst Unit) float64 {
	bytes := value * src.Bytes
	return bytes / dst.Bytes
}

// FormatResult formats a conversion result neatly.
func FormatResult(value float64, src Unit, result float64, dst Unit) string {
	return fmt.Sprintf("%s %s  =  %s %s",
		formatNumber(value), src.Abbreviation,
		formatNumber(result), dst.Abbreviation,
	)
}

// formatNumber prints a clean number: integer if whole, else up to 10 decimals stripped of trailing zeros.
func formatNumber(f float64) string {
	if f == math.Trunc(f) && f < 1e15 {
		return fmt.Sprintf("%.0f", f)
	}
	s := fmt.Sprintf("%.10f", f)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}
