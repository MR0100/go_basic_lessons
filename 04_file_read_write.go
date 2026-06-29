// Package main declares an executable program (as opposed to a library).
// Every Go program that you run directly must belong to package main and
// must define a func main() entry point somewhere in the project.
package main

// Imports bring in code from the Go standard library (and third-party modules).
// Standard library packages live under https://pkg.go.dev/std and require no
// extra installation — they ship with the Go toolchain.
import (
	// bufio — buffered I/O.
	// Wraps io.Reader / io.Writer to reduce the number of system calls by reading
	// or writing data in chunks. Commonly used for reading lines from stdin,
	// files, or network connections one line at a time.
	"bufio"

	// fmt — formatted I/O (like C's printf).
	// Prints to stdout, builds formatted strings, and scans formatted input.
	// Handles default formatting for Go's built-in types.
	"fmt"

	// os — operating-system interface.
	// Provides access to stdin, stdout, stderr, environment variables, file
	// paths, process exit, and low-level file operations.
	"os"

	// strconv — string conversions.
	// Parses strings into numeric types (int, float, bool) and converts values
	// back to strings. Essential whenever user input arrives as text.
	"strconv"
)

// fileReadWrite demonstrates reading interactive input from the terminal and
// converting a numeric string into an integer for a simple age calculation.
func fileReadWrite() {

	// bufio.NewScanner creates a Scanner that reads from os.Stdin (standard input).
	// Scanner is optimized for reading input split into tokens; by default each
	// token is one line (delimited by '\n'). It handles large input efficiently
	// without loading everything into memory at once.
	scanner := bufio.NewScanner(os.Stdin)

	// fmt.Println writes a line to standard output (os.Stdout) and appends a newline.
	fmt.Println("Enter your name: ")

	// scanner.Scan() advances to the next line of input and returns true if data
	// was read. It blocks until the user presses Enter. Returns false at EOF or
	// on a read error (check scanner.Err() in production code).
	scanner.Scan()

	// scanner.Text() returns the current line as a string (without the trailing '\n').
	input := scanner.Text()

	// fmt.Printf formats and prints without adding a newline.
	// %q prints the string in Go syntax — double-quoted with escaped special chars.
	fmt.Printf("You entered: %q", input)

	fmt.Printf("\nType the year you were born: ")
	scanner.Scan()

	// strconv.ParseInt converts a string to int64.
	//   scanner.Text() — the raw input, e.g. "1990"
	//   10           — base (decimal)
	//   64           — bit size of the resulting integer type
	// Returns (value, error). The blank identifier _ discards the error here;
	// invalid input would leave yob as 0 — prefer checking err in real programs.
	yob, _ := strconv.ParseInt(scanner.Text(), 10, 64)

	// Arithmetic on int64; 2026 is an untyped integer constant promoted to int64.
	age := 2026 - yob
	fmt.Printf("You are %d years old", age)

}
