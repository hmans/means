package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hmans/means/collection"
	"github.com/hmans/means/internal/mcpserver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestRefsCLIAndMCP(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c, err := collection.Init(t.TempDir(), []byte(`{"properties":{"parent":{"x-means-ref":true}}}`))
	if err != nil {
		t.Fatal(err)
	}
	create := func(title, parent string) string {
		t.Helper()
		doc, err := c.Create(ctx, collection.CreateOptions{Title: title, Data: map[string]any{"parent": parent}})
		if err != nil {
			t.Fatal(err)
		}
		return doc.ID
	}
	id := create("Focus", "gone")
	child := create("Child\nTitle", id)
	var out, stderr bytes.Buffer
	args := []string{"refs", id, "--path", c.Path()}
	if err := Execute(args, nil, &out, &stderr, "test"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Outgoing", "Incoming", "/parent", "gone", "(unresolved)", child, "Child Title"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %s: %s", want, &out)
		}
	}
	out.Reset()
	if err := Execute(append(args, "--json"), nil, &out, &stderr, "test"); err != nil {
		t.Fatal(err)
	}
	var got collection.RefsResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.ID != id || len(got.Incoming) != 1 || got.Incoming[0].ID != child || len(got.Outgoing) != 1 || !got.Outgoing[0].Unresolved {
		t.Fatalf("refs: %s", &out)
	}
	server, err := mcpserver.New(c.Path(), "test")
	if err != nil {
		t.Fatal(err)
	}
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "refs", Arguments: map[string]any{"id": id}})
	if err != nil || result.IsError || len(result.Content) != 0 {
		t.Fatalf("refs: %+v %v", result, err)
	}
	wire, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var fromMCP collection.RefsResult
	if err := json.Unmarshal(wire, &fromMCP); err != nil || !reflect.DeepEqual(got, fromMCP) {
		t.Fatalf("MCP refs: %s", wire)
	}
}
