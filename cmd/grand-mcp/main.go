// Command grand-mcp runs the grand world simulation in-process and exposes
// it to MCP clients over a stdio MCP session (plan #32, process model (a):
// one world per process). It is the I/O boundary for the MCP slice: flags,
// construction content loading, save/load file access (the only place save
// paths are touched), and stdio wiring. The simulation itself is pure
// engine/; the shared control surface is control/; the MCP adapter is mcp/.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/s1rlon/grand/control"
	"github.com/s1rlon/grand/engine"
	"github.com/s1rlon/grand/engine/construction"
	"github.com/s1rlon/grand/mcp"
)

// constructionContentPath is where construction definitions live, relative
// to the current working directory (run from the repo root), same as
// cmd/grand. The wire-loader duplication is planned (plan #32): dedupe when
// a shared content package earns its keep.
const constructionContentPath = "data/construction/definitions.json"

const usage = `grand-mcp - MCP control service (in-process stdio server)

usage:
  grand-mcp --seed <n>          fresh world from seed
  grand-mcp --save <path>       resume world from a save file

  --seed <n>     world seed (integer)
  --save <path>  save file to resume from

Exactly one of --seed / --save is required. Construction definitions are
read from data/construction/definitions.json relative to the current
directory — run from the repo root. The server speaks MCP over stdio:
world state queries, time advance, save/load (tool surface: mcp/).
`

func main() {
	fs := flag.NewFlagSet("grand-mcp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	seed := fs.Int64("seed", 0, "world seed (fresh world)")
	savePath := fs.String("save", "", "save file to resume from")

	if err := fs.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			// -h / -help: usage already printed to stderr; exit 0.
			return
		}
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var haveSeed, haveSave bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "seed":
			haveSeed = true
		case "save":
			haveSave = true
		}
	})
	if haveSeed == haveSave {
		fmt.Fprintln(os.Stderr, "exactly one of --seed or --save is required")
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	// Build the one world this process owns: fresh from seed, or resumed
	// from a save file (the engine snapshot seam).
	var world *engine.World
	if haveSave {
		data, err := os.ReadFile(*savePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "reading save %s: %v\n", *savePath, err)
			os.Exit(1)
		}
		world, err = engine.Restore(data)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		defs, err := loadConstructionDefinitions()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		world = engine.NewWorld(*seed, defs)
	}

	ctl := control.New(world)
	srv := mcp.NewServer(ctl, mcp.FileIO{
		ReadFile: os.ReadFile,
		WriteFile: func(path string, data []byte) error {
			return os.WriteFile(path, data, 0o644)
		},
	})
	// Run blocks until the client closes the connection (clean: nil).
	if err := srv.Run(context.Background(), &mcpsdk.StdioTransport{}); err != nil {
		fmt.Fprintf(os.Stderr, "mcp server: %v\n", err)
		os.Exit(1)
	}
}

// wireDefinition is the on-disk JSON shape of one construction definition —
// duplication of cmd/grand's wire loader, sanctioned by plan #32.
type wireDefinition struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	DurationDays     int64  `json:"duration_days"`
	DevelopmentDelta int64  `json:"development_delta"`
}

// loadConstructionDefinitions reads the construction content, wire-decodes
// it (stdlib JSON), orders it ascending by ID, and validates it via the
// engine's pure schema — same contract as cmd/grand.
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
