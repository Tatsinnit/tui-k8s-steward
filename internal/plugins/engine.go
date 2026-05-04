package plugins

import (
	"fmt"
	"os"
	"path/filepath"

	lua "github.com/yuin/gopher-lua"
)

// Engine manages Lua plugin loading and execution.
type Engine struct {
	state   *lua.LState
	scripts []string
}

// New creates a plugin engine and loads all .lua files from the given directory.
func New(pluginDir string) (*Engine, error) {
	e := &Engine{
		state: lua.NewState(),
	}

	entries, err := os.ReadDir(pluginDir)
	if err != nil {
		if os.IsNotExist(err) {
			return e, nil // no plugins dir is fine
		}
		return nil, fmt.Errorf("reading plugin dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".lua" {
			continue
		}
		path := filepath.Join(pluginDir, entry.Name())
		if err := e.state.DoFile(path); err != nil {
			return nil, fmt.Errorf("loading plugin %s: %w", entry.Name(), err)
		}
		e.scripts = append(e.scripts, entry.Name())
	}

	return e, nil
}

// Loaded returns the names of loaded plugin scripts.
func (e *Engine) Loaded() []string {
	return e.scripts
}

// Close releases the Lua state.
func (e *Engine) Close() {
	if e.state != nil {
		e.state.Close()
	}
}
