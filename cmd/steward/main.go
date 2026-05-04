package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tatsatmishra/tui-k8s-steward/internal/ai"
	"github.com/tatsatmishra/tui-k8s-steward/internal/plugins"
	"github.com/tatsatmishra/tui-k8s-steward/internal/registry"
	"github.com/tatsatmishra/tui-k8s-steward/internal/tui"
)

func main() {
	// build command registry
	reg := registry.New()
	reg.Register(registry.AKSCommands())
	reg.Register(registry.GadgetCommands())
	reg.Register(registry.ToolsCommands())

	// detect AI provider
	aiProvider := ai.Detect()
	if aiProvider != nil {
		fmt.Fprintf(os.Stderr, "AI: %s detected\n", aiProvider.Name())
	}

	// load plugins (best-effort)
	eng, err := plugins.New("plugins")
	if err != nil {
		fmt.Fprintf(os.Stderr, "plugins: %v\n", err)
	} else if loaded := eng.Loaded(); len(loaded) > 0 {
		fmt.Fprintf(os.Stderr, "plugins: loaded %v\n", loaded)
	}
	if eng != nil {
		defer eng.Close()
	}

	// run TUI
	model := tui.New(reg, aiProvider)
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
