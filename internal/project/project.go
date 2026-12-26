// Package project reads and writes a list of servers.
//
// A project is a file with "mcpServers", the one that Claude Code, Claude Desktop and Cursor already
// use. So there is nothing to import, and a team can keep it in its repository.
package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

// Server is how to reach one server, as it is written. A ${NAME} in it is not filled in yet.
type Server struct {
	Type    string            `json:"type,omitempty"`
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	Cwd     string            `json:"cwd,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// fields are the ones above. The others that a server has belong to another program.
var fields = []string{"type", "command", "args", "env", "cwd", "url", "headers"}

// Named is a server with its name.
type Named struct {
	Name string `json:"name"`
	Server
}

// File is a project that was read.
type File struct {
	path    string
	top     object
	key     string // "mcpServers", or "servers" in VS Code
	servers object
}

// Read reads a project.
func Read(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s is not there any more", path)
		}
		return nil, err
	}
	f := &File{path: path, key: "mcpServers"}
	if len(bytes.TrimSpace(b)) == 0 {
		return f, nil
	}
	if err := json.Unmarshal(b, &f.top); err != nil {
		return nil, fmt.Errorf("%s is not JSON: %w", filepath.Base(path), err)
	}
	if _, ok := f.top.values[f.key]; !ok {
		if _, ok := f.top.values["servers"]; ok {
			f.key = "servers"
		}
	}
	if raw, ok := f.top.values[f.key]; ok {
		if err := json.Unmarshal(raw, &f.servers); err != nil {
			return nil, fmt.Errorf("%q in %s: %w", f.key, filepath.Base(path), err)
		}
	}
	return f, nil
}

// Create starts an empty project. It does not touch a file that is there.
func Create(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	_, err = f.WriteString("{\n  \"mcpServers\": {}\n}\n")
	return err
}

// Servers are in the order of the file.
func (f *File) Servers() ([]Named, error) {
	all := []Named{}
	for _, name := range f.servers.names {
		n := Named{Name: name}
		if err := json.Unmarshal(f.servers.values[name], &n.Server); err != nil {
			return nil, fmt.Errorf("the server %s in %s: %w", name, filepath.Base(f.path), err)
		}
		all = append(all, n)
	}
	return all, nil
}

// Server finds one by its name.
func (f *File) Server(name string) (Server, error) {
	all, err := f.Servers()
	if err != nil {
		return Server{}, err
	}
	for _, n := range all {
		if n.Name == name {
			return n.Server, nil
		}
	}
	return Server{}, fmt.Errorf("there is no server called %s in %s", name, filepath.Base(f.path))
}

// Put writes a server. If was is not empty, it is the name that this server had.
func (f *File) Put(was string, n Named) error {
	n.Name = strings.TrimSpace(n.Name)
	_, taken := f.servers.values[n.Name]
	switch {
	case n.Name == "":
		return errors.New("a server needs a name")
	case taken && was != n.Name:
		return fmt.Errorf("there is another server called %s", n.Name)
	case (n.Command == "") == (n.URL == ""):
		return errors.New("a server needs a command or an address, and not both")
	}
	if was != "" {
		f.servers.rename(was, n.Name)
	}
	var entry, known object
	if old, ok := f.servers.values[n.Name]; ok {
		if err := json.Unmarshal(old, &entry); err != nil {
			return err
		}
	}
	// Each program wants another type, so the one that is there stays while it is true.
	var had Server
	if len(entry.names) > 0 {
		_ = json.Unmarshal(f.servers.values[n.Name], &had)
	}
	switch n.Type = had.Type; {
	case n.URL != "" && had.URL == "":
		n.Type = "http" // Claude Code asks for it
	case n.URL == "" && had.URL != "":
		n.Type = ""
	}
	b, err := plain(n.Server)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, &known); err != nil {
		return err
	}
	for _, field := range fields {
		if value, ok := known.values[field]; ok {
			entry.set(field, value)
		} else {
			entry.remove(field)
		}
	}
	if b, err = entry.MarshalJSON(); err != nil {
		return err
	}
	f.servers.set(n.Name, b)
	return nil
}

// Remove takes a server out.
func (f *File) Remove(name string) { f.servers.remove(name) }

// Write saves the project, whole or not at all.
func (f *File) Write() error {
	servers, err := f.servers.MarshalJSON()
	if err != nil {
		return err
	}
	f.top.set(f.key, servers)
	b, err := f.top.MarshalJSON()
	if err != nil {
		return err
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, b, "", "  "); err != nil {
		return err
	}
	pretty.WriteByte('\n')
	return Save(f.path, pretty.Bytes())
}

// Save writes a file next to the old one, and then changes one for the other. If the path is a link, the
// file that it points to changes.
func Save(path string, b []byte) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	mode := os.FileMode(0o600)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	next, err := os.CreateTemp(filepath.Dir(path), ".yamabiko-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(next.Name()) }()
	_, err = next.Write(b)
	if err := errors.Join(err, next.Chmod(mode), next.Close()); err != nil {
		return err
	}
	return os.Rename(next.Name(), path)
}

var variable = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(:-([^}]*))?\}`)

// Fill puts the values where ${NAME} is, and gives the names that nobody knows. ${NAME:-this} has a value
// for when nobody does. It is the way of Claude Code.
func (s Server) Fill(value func(name string) (string, bool)) (Server, []string) {
	var missing []string
	fill := func(text string) string {
		return variable.ReplaceAllStringFunc(text, func(found string) string {
			part := variable.FindStringSubmatch(found)
			if v, ok := value(part[1]); ok {
				return v
			}
			if part[2] != "" {
				return part[3]
			}
			if !slices.Contains(missing, part[1]) {
				missing = append(missing, part[1])
			}
			return found
		})
	}
	each := func(m map[string]string) map[string]string {
		filled := make(map[string]string, len(m))
		for k, v := range m {
			filled[k] = fill(v)
		}
		return filled
	}
	s.Command, s.Cwd, s.URL = fill(s.Command), fill(s.Cwd), fill(s.URL)
	s.Args = slices.Clone(s.Args)
	for i, a := range s.Args {
		s.Args[i] = fill(a)
	}
	s.Env, s.Headers = each(s.Env), each(s.Headers)
	slices.Sort(missing)
	return s, missing
}

// Place is a file of another program that is on this computer.
type Place struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Places finds the lists of servers that other programs keep.
func Places() []Place {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	config, _ := os.UserConfigDir()
	code := filepath.Join(config, "Code", "User", "mcp.json")
	if runtime.GOOS == "linux" {
		config = filepath.Join(home, ".config")
	}
	found := []Place{}
	for _, p := range []Place{
		{"Claude Code", filepath.Join(home, ".claude.json")},
		{"Claude Desktop", filepath.Join(config, "Claude", "claude_desktop_config.json")},
		{"Cursor", filepath.Join(home, ".cursor", "mcp.json")},
		{"VS Code", code},
	} {
		// The ones without servers are left out, because there would be nothing to see.
		if f, err := Read(p.Path); err == nil && len(f.servers.names) > 0 {
			found = append(found, p)
		}
	}
	return found
}

// Borrowed is true for a file that another program writes all the time. Yamabiko only reads those.
func Borrowed(path string) bool {
	home, err := os.UserHomeDir()
	return err == nil && filepath.Clean(path) == filepath.Join(home, ".claude.json")
}
