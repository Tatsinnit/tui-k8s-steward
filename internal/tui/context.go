package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tatsatmishra/tui-k8s-steward/internal/ai"
)

// contextPanel is Panel 2: help text, command details, and AI suggestions.
type contextPanel struct {
	commandName string
	description string
	aiHint      string
	aiResponse  string
	aiProvider  ai.Provider
	aiLoading   bool
	width       int
	height      int
}

func newContextPanel(provider ai.Provider) contextPanel {
	return contextPanel{
		aiProvider: provider,
	}
}

func (c *contextPanel) setCommand(name, description, aiHint string) {
	c.commandName = name
	c.description = description
	c.aiHint = aiHint
	c.aiResponse = ""
	c.aiLoading = false
}

func (c *contextPanel) setAIResponse(resp string) {
	c.aiResponse = resp
	c.aiLoading = false
}

func (c *contextPanel) view() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	headingStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	bodyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
	aiStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

	var b strings.Builder
	b.WriteString(titleStyle.Render("  CONTEXT & HELP") + "\n")
	b.WriteString(dimStyle.Render("  ─────────────────") + "\n")

	if c.commandName == "" {
		b.WriteString(bodyStyle.Render("  Select a command from the navigator\n  to see details and AI suggestions."))
		return b.String()
	}

	b.WriteString(headingStyle.Render(fmt.Sprintf("  %s", c.commandName)) + "\n\n")

	// wrap description lines
	for _, line := range strings.Split(c.description, "\n") {
		b.WriteString(bodyStyle.Render(fmt.Sprintf("  %s", line)) + "\n")
	}

	// AI section
	b.WriteString("\n")
	if c.aiProvider != nil {
		b.WriteString(aiStyle.Render(fmt.Sprintf("  🤖 AI (%s)", c.aiProvider.Name())) + "\n")
		if c.aiLoading {
			b.WriteString(dimStyle.Render("  thinking...") + "\n")
		} else if c.aiResponse != "" {
			for _, line := range wrapText(c.aiResponse, max(c.width-6, 40)) {
				b.WriteString(aiStyle.Render(fmt.Sprintf("  %s", line)) + "\n")
			}
		} else {
			b.WriteString(dimStyle.Render("  Press 'a' to ask AI for suggestions") + "\n")
		}
	} else {
		b.WriteString(dimStyle.Render("  AI: not configured") + "\n")
		b.WriteString(dimStyle.Render("  Set STEWARD_OPENAI_KEY or") + "\n")
		b.WriteString(dimStyle.Render("  STEWARD_OLLAMA_URL to enable") + "\n")
	}

	return b.String()
}

func wrapText(text string, width int) []string {
	if width <= 0 {
		width = 60
	}
	words := strings.Fields(text)
	var lines []string
	var current strings.Builder
	for _, w := range words {
		if current.Len()+len(w)+1 > width {
			lines = append(lines, current.String())
			current.Reset()
		}
		if current.Len() > 0 {
			current.WriteString(" ")
		}
		current.WriteString(w)
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}
	return lines
}
