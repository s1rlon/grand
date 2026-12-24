// Package mcp is the thin MCP adapter over the shared control surface
// (control/) — tool schemas and the stdio transport only, per the consultant
// directive (2026-12-14): no sim logic, no World access. Every tool maps 1:1
// onto a control facade call over one guarded facade instance. File I/O for
// the save/load tools is injected (FileIO): cmd/grand-mcp supplies the real
// os-backed implementation — the only place save paths are touched — and
// tests supply an in-memory fake.
package mcp

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/s1rlon/grand/control"
)

// FileIO gives the save/load tools their file access. Injected by the
// caller (cmd/grand-mcp in production) so this adapter stays I/O-free.
type FileIO struct {
	ReadFile  func(path string) ([]byte, error)
	WriteFile func(path string, data []byte) error
}

// Input/output shapes (thin wire types; the facade's views are the payloads).
type (
	daysIn struct {
		Days int `json:"days" jsonschema:"number of days to advance (>= 0)"`
	}
	pathIn struct {
		Path string `json:"path" jsonschema:"filesystem path of the save file"`
	}
	saveOut struct {
		Path  string `json:"path"`
		Bytes int    `json:"bytes"`
	}
)

// NewServer builds the MCP server: the six slice-1 tools, each a thin 1:1
// mapping onto the control facade.
func NewServer(ctl *control.Control, files FileIO) *mcpsdk.Server {
	srv := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "grand-mcp", Version: "0.1.0"}, nil)

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "world.get_state",
		Description: "Return the world's seed, current day, canonical state hash, and location/pop counts.",
	}, func(context.Context, *mcpsdk.CallToolRequest, struct{}) (*mcpsdk.CallToolResult, control.State, error) {
		return nil, ctl.GetState(), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "world.list_locations",
		Description: "List every location (id, region, development), ascending by id.",
	}, func(context.Context, *mcpsdk.CallToolRequest, struct{}) (*mcpsdk.CallToolResult, []control.LocationView, error) {
		return nil, ctl.ListLocations(), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "world.list_pops",
		Description: "List every pop (id, home location, size), ascending by id.",
	}, func(context.Context, *mcpsdk.CallToolRequest, struct{}) (*mcpsdk.CallToolResult, []control.PopView, error) {
		return nil, ctl.ListPops(), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "world.advance_days",
		Description: "Advance the world by the given number of days; returns the new state (day, state hash, counts).",
	}, func(_ context.Context, _ *mcpsdk.CallToolRequest, in daysIn) (*mcpsdk.CallToolResult, control.State, error) {
		if in.Days < 0 {
			return nil, control.State{}, fmt.Errorf("days must be >= 0, got %d", in.Days)
		}
		ctl.AdvanceDays(in.Days)
		return nil, ctl.GetState(), nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "world.save",
		Description: "Persist the current world to the given file path.",
	}, func(_ context.Context, _ *mcpsdk.CallToolRequest, in pathIn) (*mcpsdk.CallToolResult, saveOut, error) {
		data, err := ctl.Save()
		if err != nil {
			return nil, saveOut{}, fmt.Errorf("snapshotting world: %w", err)
		}
		if err := files.WriteFile(in.Path, data); err != nil {
			return nil, saveOut{}, fmt.Errorf("writing save %q: %w", in.Path, err)
		}
		return nil, saveOut{Path: in.Path, Bytes: len(data)}, nil
	})

	mcpsdk.AddTool(srv, &mcpsdk.Tool{
		Name:        "world.load",
		Description: "Replace the current world from the given save file; returns the loaded state.",
	}, func(_ context.Context, _ *mcpsdk.CallToolRequest, in pathIn) (*mcpsdk.CallToolResult, control.State, error) {
		data, err := files.ReadFile(in.Path)
		if err != nil {
			return nil, control.State{}, fmt.Errorf("reading save %q: %w", in.Path, err)
		}
		if err := ctl.Load(data); err != nil {
			return nil, control.State{}, fmt.Errorf("loading save %q: %w", in.Path, err)
		}
		return nil, ctl.GetState(), nil
	})

	return srv
}
