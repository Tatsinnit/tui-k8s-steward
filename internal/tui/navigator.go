package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tatsatmishra/tui-k8s-steward/internal/registry"
)

// navigator is Panel 1: tree navigation through command groups.
type navigator struct {
	groups       []registry.Group
	groupIdx     int
	commandIdx   int
	expanded     map[int]bool
	focusedParam int
	paramValues  map[string]string
	editing      bool // true when filling params
	width        int
	height       int
}

func newNavigator(groups []registry.Group) navigator {
	return navigator{
		groups:      groups,
		expanded:    map[int]bool{0: true},
		paramValues: make(map[string]string),
	}
}

func (n *navigator) selectedCommand() *registry.Command {
	if n.groupIdx < len(n.groups) {
		g := n.groups[n.groupIdx]
		if n.commandIdx < len(g.Commands) {
			return &g.Commands[n.commandIdx]
		}
	}
	return nil
}

func (n *navigator) toggleGroup() {
	n.expanded[n.groupIdx] = !n.expanded[n.groupIdx]
}

func (n *navigator) moveUp() {
	if n.editing {
		if n.focusedParam > 0 {
			n.focusedParam--
		}
		return
	}
	if n.expanded[n.groupIdx] && n.commandIdx > 0 {
		n.commandIdx--
	} else if n.groupIdx > 0 {
		n.groupIdx--
		n.commandIdx = 0
		if n.expanded[n.groupIdx] {
			g := n.groups[n.groupIdx]
			if len(g.Commands) > 0 {
				n.commandIdx = len(g.Commands) - 1
			}
		}
	}
}

func (n *navigator) moveDown() {
	if n.editing {
		cmd := n.selectedCommand()
		if cmd != nil && n.focusedParam < len(cmd.Params)-1 {
			n.focusedParam++
		}
		return
	}
	if n.expanded[n.groupIdx] {
		g := n.groups[n.groupIdx]
		if n.commandIdx < len(g.Commands)-1 {
			n.commandIdx++
			return
		}
	}
	if n.groupIdx < len(n.groups)-1 {
		n.groupIdx++
		n.commandIdx = 0
	}
}

func (n *navigator) enterEditMode() {
	cmd := n.selectedCommand()
	if cmd == nil {
		return
	}
	n.editing = true
	n.focusedParam = 0
	n.paramValues = make(map[string]string)
	for _, p := range cmd.Params {
		n.paramValues[p.Name] = p.Default
	}
}

func (n *navigator) exitEditMode() {
	n.editing = false
	n.focusedParam = 0
}

func (n *navigator) handleParamInput(msg tea.KeyMsg) {
	cmd := n.selectedCommand()
	if cmd == nil || n.focusedParam >= len(cmd.Params) {
		return
	}
	param := cmd.Params[n.focusedParam]

	if len(param.Options) > 0 {
		// cycle through options
		current := n.paramValues[param.Name]
		for i, opt := range param.Options {
			if opt == current {
				n.paramValues[param.Name] = param.Options[(i+1)%len(param.Options)]
				return
			}
		}
		n.paramValues[param.Name] = param.Options[0]
		return
	}

	switch {
	case key.Matches(msg, key.NewBinding(key.WithKeys("backspace"))):
		v := n.paramValues[param.Name]
		if len(v) > 0 {
			n.paramValues[param.Name] = v[:len(v)-1]
		}
	default:
		if len(msg.String()) == 1 {
			n.paramValues[param.Name] += msg.String()
		}
	}
}

func (n *navigator) view() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	groupStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("4"))
	selectedStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("2"))
	dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	paramLabelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("3"))

	var b strings.Builder
	b.WriteString(titleStyle.Render("  NAVIGATOR") + "\n")
	b.WriteString(dimStyle.Render("  ─────────────") + "\n")

	if n.editing {
		cmd := n.selectedCommand()
		if cmd != nil {
			b.WriteString(selectedStyle.Render(fmt.Sprintf("  ▸ %s", cmd.Name)) + "\n\n")
			for i, p := range cmd.Params {
				cursor := "  "
				style := dimStyle
				if i == n.focusedParam {
					cursor = "▸ "
					style = paramLabelStyle
				}
				val := n.paramValues[p.Name]
				req := ""
				if p.Required {
					req = "*"
				}
				b.WriteString(fmt.Sprintf("  %s%s%s%s\n", cursor,
					style.Render(p.Name+req+": "),
					val,
					"█",
				))
			}
			b.WriteString("\n" + dimStyle.Render("  enter=run  esc=back  ↑↓=fields"))
		}
		return b.String()
	}

	for gi, g := range n.groups {
		prefix := "▸"
		if n.expanded[gi] {
			prefix = "▾"
		}
		style := groupStyle
		if gi == n.groupIdx && !n.expanded[gi] {
			style = selectedStyle
		}
		b.WriteString(style.Render(fmt.Sprintf("  %s %s %s", prefix, g.Icon, g.Name)) + "\n")

		if n.expanded[gi] {
			for ci, c := range g.Commands {
				if gi == n.groupIdx && ci == n.commandIdx {
					b.WriteString(selectedStyle.Render(fmt.Sprintf("    ▸ %s", c.Name)) + "\n")
				} else {
					b.WriteString(dimStyle.Render(fmt.Sprintf("      %s", c.Name)) + "\n")
				}
			}
		}
	}

	b.WriteString("\n" + dimStyle.Render("  ↑↓=nav  enter=select  tab=panel"))
	return b.String()
}
