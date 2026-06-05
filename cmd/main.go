// unitconv — a CLI tool to convert between computer storage units.
// Run with no arguments to enter interactive mode.
package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/NightyBlazy/unitconv/converter"
)

const version = "1.0.0"

func main() {
	args := os.Args[1:]

	// If arguments are passed, run once and exit (original behaviour)
	if len(args) > 0 {
		switch args[0] {
		case "list", "-l", "--list":
			printList()
		case "version", "-v", "--version":
			fmt.Printf("unitconv v%s\n", version)
		case "help", "-h", "--help":
			printUsage()
		default:
			runConvert(args)
		}
		return
	}

	// No arguments → interactive mode
	interactiveMode()
}

// interactiveMode keeps the tool alive, reading lines from stdin.
func interactiveMode() {
	fmt.Printf("unitconv v%s — Interactive Mode\n", version)
	fmt.Println("Type a conversion (e.g. '1 GB MB'), 'list', 'help', or 'exit' to quit.")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break // EOF (Ctrl+D)
		}

		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		switch line {
		case "exit", "quit", "q":
			fmt.Println("Goodbye!")
			return
		case "list", "-l", "--list":
			printList()
		case "version", "-v", "--version":
			fmt.Printf("unitconv v%s\n", version)
		case "help", "-h", "--help":
			printUsage()
		default:
			parts := strings.Fields(line)
			runConvert(parts)
		}

		fmt.Println()
	}
}

// runConvert handles: <value> <from> [to]
func runConvert(args []string) {
	if len(args) < 2 {
		fmt.Println("Error: not enough arguments. Example: 1 GB MB")
		return
	}

	value, err := strconv.ParseFloat(args[0], 64)
	if err != nil {
		fmt.Printf("Error: %q is not a valid number.\n", args[0])
		return
	}

	if value < 0 {
		fmt.Println("Error: value must be non-negative.")
		return
	}

	srcUnit, err := converter.Resolve(args[1])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	// Convert to ALL units if no destination given
	if len(args) == 2 {
		convertToAll(value, srcUnit)
		return
	}

	dstUnit, err := converter.Resolve(args[2])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	result := converter.Convert(value, srcUnit, dstUnit)
	fmt.Println(converter.FormatResult(value, srcUnit, result, dstUnit))
}

// convertToAll prints the value converted into every known unit.
func convertToAll(value float64, src converter.Unit) {
	fmt.Printf("Converting %g %s (%s):\n\n", value, src.Abbreviation, src.Name)

	type row struct {
		unit   converter.Unit
		result float64
	}
	var rows []row
	for _, u := range converter.Units {
		rows = append(rows, row{u, converter.Convert(value, src, u)})
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].unit.Bytes < rows[j].unit.Bytes
	})

	for _, r := range rows {
		fmt.Printf("  %-5s  %-10s  %s\n", r.unit.Abbreviation, r.unit.Name, formatNumber(r.result))
	}
}

// printList prints all known units in a table.
func printList() {
	fmt.Println("Supported units:\n")
	fmt.Printf("  %-6s  %-10s  %-18s  %s\n", "Input", "Abbrev", "Name", "Size in Bytes")
	fmt.Println("  " + strings.Repeat("-", 60))

	type entry struct {
		key  string
		unit converter.Unit
	}
	var entries []entry
	for k, u := range converter.Units {
		entries = append(entries, entry{k, u})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].unit.Bytes < entries[j].unit.Bytes
	})

	for _, e := range entries {
		fmt.Printf("  %-6s  %-10s  %-18s  %g\n",
			e.key, e.unit.Abbreviation, e.unit.Name, e.unit.Bytes)
	}

	fmt.Println("\nNote: unit matching is case-insensitive (except 'B' = Byte, 'b' = Bit).")
}

func printUsage() {
	fmt.Printf(`unitconv v%s — Computer unit converter

Interactive mode (default):
  Just run: ./unitconv

Single command mode:
  unitconv <value> <from> <to>    Convert between two units
  unitconv <value> <from>         Convert to all units
  unitconv list                   List all supported units
  unitconv version                Show version

Examples:
  1 GB MB
  1024 MiB GiB
  500 MB
  8 b B
  1 TB

`, version)
}

func formatNumber(f float64) string {
	s := fmt.Sprintf("%.10f", f)
	for len(s) > 1 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if len(s) > 0 && s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	return s
}
