// Command grand is the headless runner for the grand world simulation.
//
// It is the only place in the project that performs OS interaction: the
// engine/ package is a pure library (no I/O). This slice is headless only —
// no TUI, no other subcommands.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/s1rlon/grand/engine"
)

const usage = `grand - headless world simulation runner

usage:
  grand run --seed <n> --days <n>

  --seed <n>   world seed (integer; required)
  --days <n>   number of days to simulate (integer >= 0; required)

Builds the deterministic placeholder world from the seed, advances it the
given number of discrete days, and prints the final canonical state hash
(SHA-256, hex) on one line. Same seed + same days -> same hash.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "run":
		run(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}

// run implements `grand run --seed <n> --days <n>`. Missing or invalid
// arguments print usage and exit non-zero.
func run(args []string) {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	seed := fs.Int64("seed", 0, "world seed")
	days := fs.Int("days", 0, "number of days to simulate")

	if err := fs.Parse(args); err != nil {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "unexpected argument %q\n\n", fs.Arg(0))
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	// Both --seed and --days must be explicitly provided.
	var haveSeed, haveDays bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "seed":
			haveSeed = true
		case "days":
			haveDays = true
		}
	})
	if !haveSeed || !haveDays {
		fmt.Fprintln(os.Stderr, "both --seed and --days are required")
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if *days < 0 {
		fmt.Fprintln(os.Stderr, "--days must be >= 0")
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	w := engine.NewWorld(*seed)
	w.AdvanceDays(*days)
	fmt.Println(w.StateHash())
}
