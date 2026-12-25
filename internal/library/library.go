// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id

// Package library keeps MCP server definitions once and hands them to the
// client adapters that can carry them. It owns no writer of its own: every
// file is written by the adapter's ordinary Apply, so atomic writes, backups
// and the path guard stay exactly as they are.
//
// A store with no definitions is the default state and does nothing.
package library

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yanstd888/9routerx/internal/clientconfig"
)

// Server is one MCP server definition: a stdio command a client starts.
// Remote servers (url + headers) are not stored yet; add the transport fields
// when a carrier can write them.
type Server struct {
	Name    string            `json:"name"`
	Command string            `json:"command"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
}

// Store is the one file the definitions live in. A store whose file does not
// exist is empty, not an error: that is the default-off state.
type Store struct {
	path string
}

// Path is where the library lives under a data dir.
func Path(dataDir string) string { return filepath.Join(dataDir, "library", "mcp.json") }

// Open points a store at a definitions file. Nothing is created until the
// first Put.
func Open(path string) *Store { return &Store{path: path} }

// All reads the definitions back, in the order they were added.
func (s *Store) All() ([]Server, error) {
	b, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("library: read %s: %w", s.path, err)
	}
	var out []Server
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("library: parse %s: %w", s.path, err)
	}
	return out, nil
}

// Put adds a definition, or replaces the one with the same name in place.
func (s *Store) Put(srv Server) error {
	if err := srv.check(); err != nil {
		return err
	}
	all, err := s.All()
	if err != nil {
		return err
	}
	replaced := false
	for i := range all {
		if all[i].Name == srv.Name {
			all[i] = srv
			replaced = true
		}
	}
	if !replaced {
		all = append(all, srv)
	}
	return s.write(all)
}

// Remove deletes the definition with that name; an unknown name is a no-op.
func (s *Store) Remove(name string) error {
	all, err := s.All()
	if err != nil {
		return err
	}
	kept := make([]Server, 0, len(all))
	for _, srv := range all {
		if srv.Name != name {
			kept = append(kept, srv)
		}
	}
	return s.write(kept)
}

// Inject hands every definition to every adapter through its ordinary Apply.
// With no definitions it does nothing at all: no adapter runs and no file is
// touched.
func (s *Store) Inject(adapters []clientconfig.Adapter, opts clientconfig.Options) ([]clientconfig.Result, error) {
	all, err := s.All()
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, nil
	}
	servers := make([]clientconfig.MCPServer, len(all))
	for i, srv := range all {
		servers[i] = clientconfig.MCPServer{
			Name: srv.Name, Command: srv.Command, Args: srv.Args, Env: srv.Env,
		}
	}
	opts.MCPServers = servers
	results := make([]clientconfig.Result, 0, len(adapters))
	for _, a := range adapters {
		r, err := a.Apply(opts)
		if err != nil {
			return results, fmt.Errorf("%s: %w", a.ID(), err)
		}
		results = append(results, r)
	}
	return results, nil
}

// write replaces the file atomically: a crash never leaves half a definition.
func (s *Store) write(all []Server) error {
	b, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return fmt.Errorf("library: encode: %w", err)
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("library: create %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".mcp-*.tmp")
	if err != nil {
		return fmt.Errorf("library: temp file in %s: %w", dir, err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("library: chmod: %w", err)
	}
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("library: write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("library: close: %w", err)
	}
	if err := os.Rename(tmp.Name(), s.path); err != nil {
		return fmt.Errorf("library: rename: %w", err)
	}
	return nil
}

// check refuses a definition that would write an unusable client entry.
func (srv Server) check() error {
	if strings.TrimSpace(srv.Name) == "" {
		return errors.New("library: server name is required")
	}
	if srv.Name != strings.TrimSpace(srv.Name) {
		return fmt.Errorf("library: server name %q has surrounding space", srv.Name)
	}
	if strings.TrimSpace(srv.Command) == "" {
		return fmt.Errorf("library: server %q: command is required", srv.Name)
	}
	return nil
}
