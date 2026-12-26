// Teahouse is a small MCP server to try Yamabiko with. It has one of each thing that a server can do,
// also the ones that go wrong.
//
//	teahouse                      speaks over the standard input and output
//	teahouse --http :8080         speaks over HTTP, at /mcp
//	teahouse --noisy              prints where it should not, as many servers do by mistake
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type tea struct {
	Name    string  `json:"name"`
	Kind    string  `json:"kind"`
	Price   float64 `json:"price"`
	Celsius int     `json:"celsius"`
	Seconds int     `json:"seconds"`
}

var menu = []tea{
	{"Sencha", "green", 4.5, 75, 60},
	{"Gyokuro", "green", 9, 55, 120},
	{"Hojicha", "roasted", 4, 90, 30},
	{"Genmaicha", "roasted", 3.5, 85, 60},
	{"Wakoucha", "black", 5, 95, 180},
}

const house = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 100" width="480" height="300"><rect width="160" height="100" fill="#f1f0ed"/><path d="M20 48 80 18l60 30z" fill="#17181b"/><path d="M34 48h92v36H34z" fill="#fff" stroke="#17181b" stroke-width="3"/><path d="M66 48h28v18H66z" fill="#e8452c"/><path d="M80 48v18" stroke="#fff" stroke-width="2"/></svg>`

func main() {
	address := flag.String("http", "", "speak over HTTP, at this address")
	noisy := flag.Bool("noisy", false, "print a line that is not a message to the standard output")
	flag.Parse()
	log.SetFlags(0)
	log.SetPrefix("teahouse: ")

	server := open()
	if *address != "" {
		listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", *address)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("open at http://%s/mcp", listener.Addr())
		handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true})
		mux := http.NewServeMux()
		mux.Handle("/mcp", handler)
		log.Fatal((&http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}).Serve(listener))
	}
	if *noisy {
		fmt.Println("Teahouse is running!")
	}
	log.Print("open")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
		log.Print(err)
		os.Exit(1)
	}
}

func yes() *bool { b := true; return &b }
func no() *bool  { b := false; return &b }

func open() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "teahouse", Title: "Teahouse", Version: "1.0.0"}, &mcp.ServerOptions{
		Instructions: "A small teahouse. Search the menu before you order.",
	})
	tools(s)
	resources(s)
	prompts(s)
	return s
}

func text(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}}}
}

func tools(s *mcp.Server) {
	least, most := 1.0, 12.0

	mcp.AddTool(s, &mcp.Tool{
		Name: "search_menu", Title: "Search the menu", Description: "Find teas by name, kind or price.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: no()},
		InputSchema: &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{
			"query":     {Type: "string", Description: "Part of the name"},
			"kind":      {Type: "string", Enum: []any{"green", "roasted", "black"}},
			"max_price": {Type: "number", Description: "In dollars, for a cup", Minimum: new(float64)},
		}},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in struct {
		Query    string  `json:"query"`
		Kind     string  `json:"kind"`
		MaxPrice float64 `json:"max_price"`
	},
	) (*mcp.CallToolResult, struct {
		Teas []tea `json:"teas"`
	}, error,
	) {
		out := struct {
			Teas []tea `json:"teas"`
		}{Teas: []tea{}}
		for _, t := range menu {
			if strings.Contains(strings.ToLower(t.Name), strings.ToLower(in.Query)) &&
				(in.Kind == "" || in.Kind == t.Kind) && (in.MaxPrice == 0 || t.Price <= in.MaxPrice) {
				out.Teas = append(out.Teas, t)
			}
		}
		return nil, out, nil
	})

	var orders atomic.Int64
	mcp.AddTool(s, &mcp.Tool{
		Name: "place_order", Title: "Place an order", Description: "Order some cups. The kitchen starts right away.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: no()},
		InputSchema: &jsonschema.Schema{
			Type: "object", Required: []string{"items"},
			Properties: map[string]*jsonschema.Schema{
				"items": {Type: "array", MinItems: new(1), Items: &jsonschema.Schema{
					Type: "object", Required: []string{"tea", "cups"},
					Properties: map[string]*jsonschema.Schema{
						"tea":  {Type: "string", Description: "The name, as it is in the menu"},
						"cups": {Type: "integer", Minimum: &least, Maximum: &most, Default: json.RawMessage("1")},
					},
				}},
				"to_go": {Type: "boolean", Description: "In paper cups", Default: json.RawMessage("false")},
				"note":  {Type: "string", Description: "Something that the kitchen should know"},
				"card":  {Type: "integer", Description: "The number of your card. They are long"},
			},
		},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in struct {
		Items []struct {
			Tea  string `json:"tea"`
			Cups int    `json:"cups"`
		} `json:"items"`
		ToGo bool   `json:"to_go"`
		Note string `json:"note"`
		Card int64  `json:"card"`
	},
	) (*mcp.CallToolResult, any, error) {
		total := 0.0
		for _, item := range in.Items {
			t, ok := find(item.Tea)
			if !ok {
				return nil, nil, fmt.Errorf("there is no %s in the menu", item.Tea)
			}
			total += t.Price * float64(item.Cups)
		}
		order := text("Order %d is in the kitchen. It costs $%.2f.", orders.Add(1), total)
		if in.Card != 0 {
			order.StructuredContent = map[string]int64{"card": in.Card}
		}
		return order, nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "brew", Title: "Brew a tea", Description: "Takes some seconds, and says how it goes.",
		InputSchema: &jsonschema.Schema{
			Type: "object", Required: []string{"tea"},
			Properties: map[string]*jsonschema.Schema{
				"tea":     {Type: "string"},
				"seconds": {Type: "integer", Minimum: &least, Maximum: &most, Default: json.RawMessage("3")},
			},
		},
	}, func(ctx context.Context, r *mcp.CallToolRequest, in struct {
		Tea     string `json:"tea"`
		Seconds int    `json:"seconds"`
	},
	) (*mcp.CallToolResult, any, error) {
		for i := range in.Seconds {
			if token := r.Params.GetProgressToken(); token != nil {
				_ = r.Session.NotifyProgress(ctx, &mcp.ProgressNotificationParams{
					ProgressToken: token, Progress: float64(i), Total: float64(in.Seconds), Message: "Steeping",
				})
			}
			select {
			case <-ctx.Done():
				log.Print("somebody left before the tea was ready")
				return nil, nil, ctx.Err()
			case <-time.After(time.Second):
			}
		}
		return text("Your %s is ready.", in.Tea), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "reserve_table", Title: "Reserve a table", Description: "Asks for a name in the middle of the call.",
	}, func(_ context.Context, r *mcp.CallToolRequest, in struct {
		People int `json:"people" jsonschema:"how many are coming"`
	},
	) (*mcp.CallToolResult, any, error) {
		said, ok := r.Params.InputResponses["who"].(*mcp.ElicitResult)
		if !ok {
			return &mcp.CallToolResult{InputRequests: mcp.InputRequestMap{"who": &mcp.ElicitParams{
				Mode:    "form",
				Message: "Who is the table for?",
				RequestedSchema: &jsonschema.Schema{
					Type: "object", Required: []string{"name"},
					Properties: map[string]*jsonschema.Schema{
						"name":  {Type: "string", Title: "Name"},
						"quiet": {Type: "boolean", Title: "A quiet corner"},
					},
				},
			}}}, nil, nil
		}
		if said.Action != "accept" {
			return text("No table was reserved."), nil, nil
		}
		return text("A table for %d, for %v.", in.People, said.Content["name"]), nil, nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name: "smash_cups", Title: "Smash the cups", Description: "Always fails. It is here to show what an error looks like.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: yes()},
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		log.Print("somebody tried to smash the cups")
		return nil, nil, errors.New("the owner is looking at you")
	})
}

func find(name string) (tea, bool) {
	for _, t := range menu {
		if strings.EqualFold(t.Name, name) {
			return t, true
		}
	}
	return tea{}, false
}

func resources(s *mcp.Server) {
	content := func(uri, kind, text string) *mcp.ReadResourceResult {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: kind, Text: text}}}
	}
	s.AddResource(&mcp.Resource{URI: "teahouse://menu", Name: "menu", Title: "The menu", Description: "Every tea, with its price", MIMEType: "application/json"},
		func(_ context.Context, r *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			b, err := json.MarshalIndent(menu, "", "  ")
			return content(r.Params.URI, "application/json", string(b)), err
		})
	s.AddResource(&mcp.Resource{URI: "teahouse://rules", Name: "rules", Title: "Rules of the house", MIMEType: "text/markdown"},
		func(_ context.Context, r *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return content(r.Params.URI, "text/markdown", "# Rules\n\n1. Leave your shoes at the door.\n2. Nobody hurries.\n"), nil
		})
	s.AddResource(&mcp.Resource{URI: "teahouse://house", Name: "house", Title: "The house", Description: "A drawing", MIMEType: "image/svg+xml"},
		func(_ context.Context, r *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: r.Params.URI, MIMEType: "image/svg+xml", Blob: []byte(house)}}}, nil
		})
	s.AddResourceTemplate(&mcp.ResourceTemplate{URITemplate: "teahouse://tea/{name}", Name: "tea", Title: "One tea", Description: "How to brew it", MIMEType: "text/plain"},
		func(_ context.Context, r *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			t, ok := find(strings.TrimPrefix(r.Params.URI, "teahouse://tea/"))
			if !ok {
				return nil, mcp.ResourceNotFoundError(r.Params.URI)
			}
			return content(r.Params.URI, "text/plain", fmt.Sprintf("%s: %d seconds at %d degrees.", t.Name, t.Seconds, t.Celsius)), nil
		})
}

func prompts(s *mcp.Server) {
	s.AddPrompt(&mcp.Prompt{
		Name: "recommend", Title: "Recommend a tea", Description: "For somebody who does not know what to drink",
		Arguments: []*mcp.PromptArgument{
			{Name: "mood", Description: "How they feel", Required: true},
			{Name: "hour", Description: "The time of the day"},
		},
	}, func(_ context.Context, r *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		ask := "Recommend one tea of the menu to somebody who feels " + r.Params.Arguments["mood"]
		if hour := r.Params.Arguments["hour"]; hour != "" {
			ask += ", at " + hour
		}
		return &mcp.GetPromptResult{Description: "A tea for a mood", Messages: []*mcp.PromptMessage{
			{Role: "user", Content: &mcp.TextContent{Text: ask + ". Say why in one sentence."}},
		}}, nil
	})
}
