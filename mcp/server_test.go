package mcp

// Adapter tests (plan #32 step 3): every tool is driven through a real MCP
// client session over the SDK in-memory transport. Fixture worlds use
// engine.NewWorld (test-only); the adapter itself never imports engine.

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/s1rlon/grand/control"
	"github.com/s1rlon/grand/engine"
	"github.com/s1rlon/grand/engine/construction"
)

func testDefs() []construction.Definition {
	return []construction.Definition{
		{ID: 1, Name: "palisade", DurationDays: 20, DevelopmentDelta: 1},
		{ID: 2, Name: "stone walls", DurationDays: 40, DevelopmentDelta: 2},
	}
}

// fakeFiles is an in-memory FileIO for hermetic save/load tests.
type fakeFiles struct{ files map[string][]byte }

func (f *fakeFiles) ReadFile(path string) ([]byte, error) {
	if d, ok := f.files[path]; ok {
		return d, nil
	}
	return nil, fmt.Errorf("open %s: no such file or directory", path)
}

func (f *fakeFiles) WriteFile(path string, data []byte) error {
	f.files[path] = data
	return nil
}

// testSession connects a real client session to a server over one facade.
func testSession(t *testing.T) (*mcpsdk.ClientSession, *fakeFiles) {
	t.Helper()
	ctl := control.New(engine.NewWorld(42, testDefs()))
	files := &fakeFiles{files: map[string][]byte{}}
	srv := NewServer(ctl, FileIO{ReadFile: files.ReadFile, WriteFile: files.WriteFile})
	ct, st := mcpsdk.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = srv.Run(ctx, st) }()
	cs, err := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "grand-test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs, files
}

// decode round-trips StructuredContent into T; the SDK validates output
// against the inferred schema server-side, so a decodable result is
// schema-valid.
func decode[T any](t *testing.T, res *mcpsdk.CallToolResult) T {
	t.Helper()
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("unmarshal structured content: %v", err)
	}
	return v
}

func call(t *testing.T, cs *mcpsdk.ClientSession, name string, args any) *mcpsdk.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", name, err)
	}
	if res.IsError {
		t.Fatalf("CallTool(%s): tool error: %v", name, res.Content)
	}
	return res
}

func TestToolsListed(t *testing.T) {
	cs, _ := testSession(t)
	list, err := cs.ListTools(context.Background(), &mcpsdk.ListToolsParams{})
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	got := make([]string, 0, len(list.Tools))
	for _, tool := range list.Tools {
		got = append(got, tool.Name)
	}
	want := []string{"world.get_state", "world.list_locations", "world.list_pops",
		"world.advance_days", "world.save", "world.load"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("tools = %v, want %v", got, want)
	}
}

func TestGetStateTool(t *testing.T) {
	cs, _ := testSession(t)
	res := call(t, cs, "world.get_state", nil)
	if len(res.Content) == 0 {
		t.Fatal("get_state returned no content")
	}
	st := decode[control.State](t, res)
	if st.Seed != 42 || st.Day != 0 || st.LocationCount != 32 || st.PopCount != 256 || st.StateHash == "" {
		t.Fatalf("get_state = %+v, want seed 42, day 0, counts 32/256, non-empty hash", st)
	}
}

func TestListToolsContent(t *testing.T) {
	cs, _ := testSession(t)
	locs := decode[[]control.LocationView](t, call(t, cs, "world.list_locations", nil))
	if len(locs) != 32 || locs[0].ID != 0 {
		t.Fatalf("list_locations = %d entries (first id %d), want 32 (first id 0)", len(locs), locs[0].ID)
	}
	pops := decode[[]control.PopView](t, call(t, cs, "world.list_pops", nil))
	if len(pops) != 256 || pops[0].ID != 0 {
		t.Fatalf("list_pops = %d entries (first id %d), want 256 (first id 0)", len(pops), pops[0].ID)
	}
}

func TestAdvanceDaysTool(t *testing.T) {
	cs, _ := testSession(t)
	st := decode[control.State](t, call(t, cs, "world.advance_days", map[string]any{"days": 30}))
	direct := engine.NewWorld(42, testDefs())
	direct.AdvanceDays(30)
	if st.Day != 30 || st.StateHash != direct.StateHash() {
		t.Fatalf("advance_days = day %d hash %s, want day 30 hash %s", st.Day, st.StateHash, direct.StateHash())
	}
}

func TestAdvanceDaysNegativeIsCleanError(t *testing.T) {
	cs, _ := testSession(t)
	res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name: "world.advance_days", Arguments: map[string]any{"days": -1},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !res.IsError {
		t.Fatal("advance_days(-1) did not report a tool error")
	}
	call(t, cs, "world.get_state", nil) // the session survives a tool error
}

func TestSaveLoadTools(t *testing.T) {
	cs, files := testSession(t)
	before := decode[control.State](t, call(t, cs, "world.advance_days", map[string]any{"days": 7}))
	saved := decode[saveOut](t, call(t, cs, "world.save", map[string]any{"path": "saves/test.grand"}))
	if saved.Path != "saves/test.grand" || saved.Bytes == 0 || len(files.files["saves/test.grand"]) == 0 {
		t.Fatalf("save = %+v, want path set and bytes written", saved)
	}
	call(t, cs, "world.advance_days", map[string]any{"days": 100}) // move the world on
	loaded := decode[control.State](t, call(t, cs, "world.load", map[string]any{"path": "saves/test.grand"}))
	if loaded != before {
		t.Fatalf("state after load = %+v, want pre-save %+v", loaded, before)
	}
}

func TestSaveLoadBadInputIsCleanError(t *testing.T) {
	cs, files := testSession(t)
	call(t, cs, "world.save", map[string]any{"path": "saves/good.grand"})
	files.files["saves/bad.grand"] = []byte("not json")
	for _, path := range []string{"saves/nope.grand", "saves/bad.grand"} {
		res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{
			Name: "world.load", Arguments: map[string]any{"path": path},
		})
		if err != nil || !res.IsError {
			t.Fatalf("load %s: err=%v isError=%v, want a clean tool error", path, err, res != nil && res.IsError)
		}
	}
	call(t, cs, "world.get_state", nil) // session (and world) survive bad loads
}
