// Command grand is the headless runner for the grand world simulation.
//
// It is the only place in the project that performs OS interaction: the
// engine/ package is a pure library (no I/O). This slice is headless only —
// no TUI, no other subcommands.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/s1rlon/grand/engine"
	"github.com/s1rlon/grand/engine/construction"
)

// constructionContentPath is where construction definitions live, relative
// to the current working directory (run from the repo root). The engine
// never reads files: this command is the I/O boundary that decodes content
// and hands the engine parsed definitions (locked decision: JSON via the Go
// standard library; the wire format exists only here).
const constructionContentPath = "data/construction/definitions.json"

const usage = `grand - headless world simulation runner

usage:
  grand run --seed <n> --days <n>

  --seed <n>   world seed (integer; required)
  --days <n>   number of days to simulate (integer >= 0; required)

Construction definitions are read from data/construction/definitions.json
relative to the current directory — run from the repo root. Builds the
deterministic world from the seed and that content, advances it the given
number of discrete days, and prints the final canonical state hash (SHA-256,
hex) on one line. Same seed + same days + same content -> same hash.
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

// run implements `grand run --seed <n> --days <n>`. `-h`/`-help` prints
// usage (stderr, via the flag package) and exits 0, like top-level help;
// missing or invalid arguments print usage and exit non-zero.
func run(args []string) {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	seed := fs.Int64("seed", 0, "world seed")
	days := fs.Int("days", 0, "number of days to simulate")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			// -h / -help: usage already printed to stderr; exit 0,
			// consistent with top-level help.
			return
		}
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

	defs, err := loadConstructionDefinitions()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	w := engine.NewWorld(*seed, defs)
	w.AdvanceDays(*days)
	fmt.Println(w.StateHash())
}

// wireDefinition is the on-disk JSON shape of one construction definition.
// The engine's construction.Definition is the pure schema; this wire type is
// the only place the wire format exists (the decode boundary lives in
// cmd/grand — the engine never sees the wire format).
type wireDefinition struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	DurationDays     int64  `json:"duration_days"`
	DevelopmentDelta int64  `json:"development_delta"`
}

// loadConstructionDefinitions reads the construction content, wire-decodes
// it (stdlib JSON), orders it ascending by ID, and validates it via the
// engine's pure schema. Any failure — missing file, malformed JSON, invalid
// definitions — returns an error the caller turns into a stderr message and
// a non-zero exit.
func loadConstructionDefinitions() ([]construction.Definition, error) {
	data, err := os.ReadFile(constructionContentPath)
	if err != nil {
		return nil, fmt.Errorf("reading construction content %s: %w", constructionContentPath, err)
	}
	var wire []wireDefinition
	if err := json.Unmarshal(data, &wire); err != nil {
		return nil, fmt.Errorf("decoding construction content %s: %w", constructionContentPath, err)
	}
	defs := make([]construction.Definition, len(wire))
	for i, wd := range wire {
		defs[i] = construction.Definition{
			ID:               wd.ID,
			Name:             wd.Name,
			DurationDays:     wd.DurationDays,
			DevelopmentDelta: wd.DevelopmentDelta,
		}
	}
	ordered := construction.Ordered(defs)
	if err := construction.Validate(ordered); err != nil {
		return nil, fmt.Errorf("invalid construction content %s: %w", constructionContentPath, err)
	}
	return ordered, nil
}
