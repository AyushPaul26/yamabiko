// Package cli is the command yamabiko: arguments, what people read, and exit codes.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/Joaopedroaquino/yamabiko/internal/check"
	"github.com/Joaopedroaquino/yamabiko/internal/client"
	"github.com/Joaopedroaquino/yamabiko/internal/echo"
	"github.com/Joaopedroaquino/yamabiko/internal/engine"
	"github.com/Joaopedroaquino/yamabiko/internal/home"
	"github.com/Joaopedroaquino/yamabiko/internal/listen"
	"github.com/Joaopedroaquino/yamabiko/internal/tape"
)

// Streams are where it reads and writes.
type Streams = listen.Streams

// The exit codes. A script can tell a server that answers something else from one that does not answer.
const (
	fine      = 0
	different = 1
	failed    = 2
)

const usage = `yamabiko shows what an MCP client and a server say to each other.

  yamabiko look   -- <server>                 what the server has
  yamabiko call   <tool> [json] -- <server>   call a tool
  yamabiko listen -- <server>                 stand between a client and a server, and write a tape.
                                              For an address, it says which one to give to the client
  yamabiko echo   <tape>                      be a server that says again what the tape heard
  yamabiko check  <tape> -- <server>          ask the same questions, and compare the answers

<server> is a command, such as "npx my-server", or an address, such as https://example.com/mcp.

Options go before the two dashes:

  --json              for a program to read                         look, check
  --tape FILE         also write a tape                             look, call; for listen, where to write it
  --name NAME         how to call the tape                          listen
  --at HOST:PORT      where to listen, for a server with an address listen
  --header 'A: b'     goes with every request. It can repeat        look, call, listen, check
  --protocol VERSION  offer an older version of MCP                 look, call, check
  --shape             compare the fields and types, not the values  check
  --ignore PATH       do not compare this, as in content[*].text    check

It exits with 0 when all is well, 1 when an answer is an error or is different, and 2 when there is
no answer.
`

// released is the version of a release. The build writes it.
var released string

// Version says which Yamabiko this is.
func Version() string {
	if released != "" {
		return released
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return "dev"
}

type many []string

func (m *many) String() string     { return strings.Join(*m, ", ") }
func (m *many) Set(s string) error { *m = append(*m, s); return nil }

type command struct {
	Streams
	json     bool
	tape     string
	name     string
	at       string
	headers  many
	protocol string
	shape    bool
	ignore   many
	args     []string // before --
	server   []string // after --
}

var errUsage = errors.New("run yamabiko without arguments to see how to use it")

// Run does what the arguments say, and gives the exit code.
func Run(ctx context.Context, args []string, with Streams) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(with.Out, usage)
		return fine
	}
	c := command{Streams: with}
	code, err := c.run(ctx, args)
	if err != nil && ctx.Err() == nil {
		_, _ = fmt.Fprintln(with.Err, "yamabiko:", err)
	}
	return code
}

func (c *command) run(ctx context.Context, args []string) (int, error) {
	verb, rest := args[0], args[1:]
	verbs := map[string]func(context.Context) (int, error){
		"look": c.look, "call": c.call, "listen": c.listen, "echo": c.echo, "check": c.check, "serve": c.serve,
	}
	switch verb {
	case "help", "-h", "--help":
		_, _ = fmt.Fprint(c.Out, usage)
		return fine, nil
	case "version", "--version":
		_, _ = fmt.Fprintln(c.Out, "yamabiko", Version())
		return fine, nil
	}
	do, ok := verbs[verb]
	if !ok {
		return failed, fmt.Errorf("there is no command %q. %w", verb, errUsage)
	}
	for i, a := range rest {
		if a == "--" {
			rest, c.server = rest[:i], rest[i+1:]
			break
		}
	}
	f := flag.NewFlagSet(verb, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.BoolVar(&c.json, "json", false, "")
	f.StringVar(&c.tape, "tape", "", "")
	f.StringVar(&c.name, "name", "", "")
	f.StringVar(&c.at, "at", fmt.Sprintf("127.0.0.1:%d", listen.Port), "")
	f.Var(&c.headers, "header", "")
	f.StringVar(&c.protocol, "protocol", "", "")
	f.BoolVar(&c.shape, "shape", false, "")
	f.Var(&c.ignore, "ignore", "")
	// The options can go before or after the rest. The package flag stops at the first word.
	for {
		err := f.Parse(rest)
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(c.Out, usage)
			return fine, nil
		}
		if err != nil {
			return failed, fmt.Errorf("%w. %w", err, errUsage)
		}
		if f.NArg() == 0 {
			return do(ctx)
		}
		c.args, rest = append(c.args, f.Arg(0)), f.Args()[1:]
	}
}

// connect talks to the server after the two dashes.
func (c *command) connect(ctx context.Context) (*client.Session, error) {
	if len(c.server) == 0 {
		return nil, fmt.Errorf("say which server, after two dashes. %w", errUsage)
	}
	headers, err := c.with()
	if err != nil {
		return nil, err
	}
	t := client.Target{Name: c.called(), Command: c.server[0], Args: c.server[1:], Headers: headers}
	if isAddress(c.server) {
		t.URL, t.Command = c.server[0], ""
	}
	ctx, cancel := context.WithTimeout(ctx, client.Patience)
	defer cancel()
	return client.Connect(ctx, t, client.Options{
		Version: Version(), Protocol: c.protocol,
		Browse: c.browse,
	})
}

func (c *command) browse(address string) { _, _ = fmt.Fprintf(c.Err, "Log in here:\n%s\n", address) }

// with is the headers that somebody asked for.
func (c *command) with() (map[string]string, error) {
	all := map[string]string{}
	for _, h := range c.headers {
		name, value, ok := strings.Cut(h, ":")
		if !ok {
			return nil, errors.New("a header is a name and a value, as in 'Authorization: Bearer abc'")
		}
		all[strings.TrimSpace(name)] = strings.TrimSpace(value)
	}
	return all, nil
}

func isAddress(server []string) bool {
	return len(server) == 1 && (strings.HasPrefix(server[0], "http://") || strings.HasPrefix(server[0], "https://"))
}

// called is a short name for a server: the last part of a command that is not an option.
func (c *command) called() string {
	if c.name != "" {
		return c.name
	}
	if isAddress(c.server) {
		if u, err := url.Parse(c.server[0]); err == nil {
			return u.Host
		}
	}
	name := c.server[0]
	for _, a := range c.server[1:] {
		if strings.HasPrefix(a, "-") {
			continue
		}
		name = a // npx -y my-server, node server.js, uvx my-server
		break
	}
	return strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
}

// save writes a tape, if somebody asked for it.
func (c *command) save(s *client.Session) error {
	if c.tape == "" {
		return nil
	}
	f, err := home.Create(c.tape)
	if err != nil {
		return err
	}
	return errors.Join(tape.Write(f, s.Tape.Header(), s.Tape.Entries()), f.Close())
}

func (c *command) print(v any) error {
	e := json.NewEncoder(c.Out)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	return e.Encode(v)
}

func (c *command) look(ctx context.Context) (int, error) {
	s, err := c.connect(ctx)
	if err != nil {
		return failed, err
	}
	defer s.Close()
	has := map[string][]json.RawMessage{}
	var can map[string]any
	_ = json.Unmarshal(s.Info.Capabilities, &can)
	for _, kind := range []string{"tools", "resources", "templates", "prompts"} {
		capability := kind
		if kind == "templates" {
			capability = "resources"
		}
		if can[capability] == nil {
			continue
		}
		if has[kind], err = s.List(ctx, kind); err != nil {
			return failed, fmt.Errorf("the list of %s: %w", kind, err)
		}
	}
	if err := c.save(s); err != nil {
		return failed, err
	}
	if c.json {
		return fine, c.print(map[string]any{
			"server": s.Info, "tools": has["tools"], "resources": has["resources"], "templates": has["templates"], "prompts": has["prompts"],
		})
	}
	_, _ = fmt.Fprintf(c.Out, "%s %s, MCP %s\n", s.Info.Name, s.Info.Version, s.Info.Protocol)
	for _, kind := range []string{"tools", "resources", "templates", "prompts"} {
		if len(has[kind]) == 0 {
			continue
		}
		_, _ = fmt.Fprintf(c.Out, "\n%s\n", kind)
		for _, raw := range has[kind] {
			var item struct {
				Name        string `json:"name"`
				Description string `json:"description"`
				URI         string `json:"uri"`
				Template    string `json:"uriTemplate"`
			}
			_ = json.Unmarshal(raw, &item)
			called := item.Name
			if kind == "resources" || kind == "templates" { // people ask for them by their address
				called = item.URI + item.Template
			}
			first, _, _ := strings.Cut(item.Description, "\n")
			_, _ = fmt.Fprintln(c.Out, strings.TrimRight(fmt.Sprintf("  %-24s %s", called, first), " "))
		}
	}
	return fine, nil
}

func (c *command) call(ctx context.Context) (int, error) {
	if len(c.args) == 0 || len(c.args) > 2 {
		return failed, fmt.Errorf("say which tool. %w", errUsage)
	}
	arguments := json.RawMessage("{}")
	if len(c.args) == 2 {
		arguments = json.RawMessage(c.args[1])
		if !json.Valid(arguments) {
			return failed, errors.New("the arguments are not JSON")
		}
	}
	params, err := json.Marshal(map[string]any{"name": c.args[0], "arguments": arguments})
	if err != nil {
		return failed, err
	}
	s, err := c.connect(ctx)
	if err != nil {
		return failed, err
	}
	defer s.Close()
	a, err := s.Request(ctx, "tools/call", params)
	if err != nil {
		return failed, err
	}
	if err := c.save(s); err != nil {
		return failed, err
	}
	if a.Error != nil {
		return different, a.Error
	}
	if a.Doubt != "" {
		_, _ = fmt.Fprintln(c.Err, "yamabiko: a client may not accept this answer:", a.Doubt)
	}
	var said struct {
		IsError bool `json:"isError"`
	}
	_ = json.Unmarshal(a.Result, &said)
	if err := c.print(a.Result); err != nil || !said.IsError {
		return fine, err
	}
	return different, nil
}

func (c *command) listen(ctx context.Context) (int, error) {
	if len(c.server) == 0 {
		return failed, fmt.Errorf("say which server, after two dashes. %w", errUsage)
	}
	headers, err := c.with()
	if err != nil {
		return failed, err
	}
	record, file, err := home.Record(c.tape, c.called())
	if err != nil {
		return failed, err
	}
	defer func() { _ = file.Close() }()
	if !isAddress(c.server) {
		return listen.Between(ctx, c.server, c.Streams, record)
	}
	through, err := client.Through(ctx, c.server[0], headers, record, c.browse)
	if err != nil {
		return failed, err
	}
	web, err := listen.InFront(ctx, c.at, c.server[0], through, record)
	if err != nil {
		return failed, fmt.Errorf("%w. Choose another place with --at", err)
	}
	defer web.Close()
	_, _ = fmt.Fprintf(c.Err, "Give this address to the client:\n%s\n\nThe tape is %s\nTo stop, press Ctrl C.\n", web.Address, file.Name())
	<-ctx.Done()
	return fine, nil
}

func (c *command) read() (tape.Header, []tape.Entry, error) {
	if len(c.args) != 1 {
		return tape.Header{}, nil, fmt.Errorf("say which tape. %w", errUsage)
	}
	f, err := os.Open(c.args[0])
	if err != nil {
		return tape.Header{}, nil, err
	}
	defer func() { _ = f.Close() }()
	return tape.Read(f)
}

func (c *command) echo(context.Context) (int, error) {
	h, entries, err := c.read()
	if err != nil {
		return failed, err
	}
	if err := echo.New(h, entries).Serve(c.In, c.Out); err != nil {
		return failed, err
	}
	return fine, nil
}

func (c *command) check(ctx context.Context) (int, error) {
	_, entries, err := c.read()
	if err != nil {
		return failed, err
	}
	s, err := c.connect(ctx)
	if err != nil {
		return failed, err
	}
	defer s.Close()
	results := []check.Result{}
	count := map[check.Verdict]int{}
	err = check.Run(ctx, s, entries, check.How{Shape: c.shape, Ignore: c.ignore}, func(r check.Result) {
		results = append(results, r)
		count[r.Verdict]++
		if !c.json {
			c.say(r)
		}
	})
	if err != nil {
		return failed, err
	}
	if c.json {
		err = c.print(results)
	} else {
		_, err = fmt.Fprintf(c.Out, "\n%d the same, %d different, %d skipped\n", count[check.Same], count[check.Different], count[check.Skipped])
	}
	switch {
	case err != nil:
		return failed, err
	case count[check.Same]+count[check.Different] == 0:
		return failed, errors.New("there is nothing to compare in this tape")
	case count[check.Different] > 0:
		return different, nil
	}
	return fine, nil
}

func (c *command) say(r check.Result) {
	_, _ = fmt.Fprintf(c.Out, "%-9s %s %s\n", r.Verdict, r.Method, r.What)
	if r.Verdict == check.Skipped {
		_, _ = fmt.Fprintln(c.Out, "          a person answered in the middle of this one")
	}
	for _, d := range r.Changes {
		_, _ = fmt.Fprintf(c.Out, "          %s\n            was %s\n            is  %s\n", d.Path, short(d.Was), short(d.Is))
	}
}

func short(v any) string {
	if v == nil {
		return "nothing"
	}
	b, _ := json.Marshal(v)
	if r := []rune(string(b)); len(r) > 100 {
		return string(r[:100]) + "…"
	}
	return string(b)
}

func (c *command) serve(ctx context.Context) (int, error) {
	e, err := engine.New(Version())
	if err != nil {
		return failed, err
	}
	if err := e.Serve(ctx, c.In, c.Out); err != nil {
		return failed, err
	}
	return fine, nil
}
