package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	aic "github.com/tatsatmishra/tui-k8s-steward/internal/ai"
	"github.com/tatsatmishra/tui-k8s-steward/internal/registry"
)

const (
	panelNav = iota
	panelCtx
	panelExec
)

// aiResponseMsg carries an AI response back to the TUI.
type aiResponseMsg struct {
	response string
}

// Model is the top-level Bubble Tea model.
type Model struct {
	nav      navigator
	ctx      contextPanel
	exec     executor
	focus    int
	width    int
	height   int
	registry *registry.Registry
	quitting bool
}

// New creates the TUI model with a populated registry and optional AI.
func New(reg *registry.Registry, aiProvider aic.Provider) Model {
	m := Model{
		nav:      newNavigator(reg.Groups),
		ctx:      newContextPanel(aiProvider),
		exec:     newExecutor(),
		focus:    panelNav,
		registry: reg,
	}
	// set initial context
	if cmd := m.nav.selectedCommand(); cmd != nil {
		m.ctx.setCommand(cmd.Name, cmd.Description, cmd.AIHint)
	}
	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		lw, rw := m.leftWidth(), m.rightWidth()
		navH, ctxH := m.navHeight(), m.ctxHeight()
		m.nav.width = lw
		m.nav.height = navH
		m.ctx.width = lw
		m.ctx.height = ctxH
		m.exec.width = rw
		m.exec.height = m.totalPanelHeight()
		return m, nil

	case execDoneMsg:
		m.exec.mu.Lock()
		m.exec.running = false
		m.exec.exitCode = msg.exitCode
		m.exec.elapsed = msg.elapsed
		m.exec.mu.Unlock()
		return m, nil

	case execLineMsg:
		m.exec.addLine(msg.line)
		// keep listening for more lines
		return m, m.exec.waitForLine()

	case aiResponseMsg:
		m.ctx.setAIResponse(msg.response)
		return m, nil

	case tea.KeyMsg:
		// global keys
		switch msg.String() {
		case "ctrl+c", "q":
			if !m.nav.editing {
				m.quitting = true
				return m, tea.Quit
			}
		case "tab":
			if !m.nav.editing {
				m.focus = (m.focus + 1) % 3
				return m, nil
			}
		case "shift+tab":
			if !m.nav.editing {
				m.focus = (m.focus + 2) % 3
				return m, nil
			}
		}

		// panel-specific keys
		if m.focus == panelNav {
			return m.updateNav(msg)
		}
		if m.focus == panelExec {
			return m.updateExec(msg)
		}
	}

	return m, nil
}

func (m Model) updateNav(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.nav.editing {
		switch msg.String() {
		case "esc":
			m.nav.exitEditMode()
			return m, nil
		case "enter":
			// run the command
			cmd := m.nav.selectedCommand()
			if cmd != nil {
				execCmd := cmd.Build(m.nav.paramValues)
				m.nav.exitEditMode()
				m.focus = panelExec
				return m, m.exec.runCommand(execCmd)
			}
			return m, nil
		case "up":
			m.nav.moveUp()
			return m, nil
		case "down":
			m.nav.moveDown()
			return m, nil
		default:
			m.nav.handleParamInput(msg)
			return m, nil
		}
	}

	switch msg.String() {
	case "up", "k":
		m.nav.moveUp()
		if cmd := m.nav.selectedCommand(); cmd != nil {
			m.ctx.setCommand(cmd.Name, cmd.Description, cmd.AIHint)
		}
	case "down", "j":
		m.nav.moveDown()
		if cmd := m.nav.selectedCommand(); cmd != nil {
			m.ctx.setCommand(cmd.Name, cmd.Description, cmd.AIHint)
		}
	case "enter", " ":
		if m.nav.expanded[m.nav.groupIdx] && m.nav.selectedCommand() != nil {
			cmd := m.nav.selectedCommand()
			if len(cmd.Params) > 0 {
				m.nav.enterEditMode()
			} else {
				// run directly (no params)
				execCmd := cmd.Build(map[string]string{})
				m.focus = panelExec
				return m, m.exec.runCommand(execCmd)
			}
		} else {
			m.nav.toggleGroup()
		}
	case "a":
		// ask AI
		cmd := m.nav.selectedCommand()
		if cmd != nil && m.ctx.aiProvider != nil {
			m.ctx.aiLoading = true
			provider := m.ctx.aiProvider
			name := cmd.Name
			hint := cmd.AIHint
			params := m.nav.paramValues
			return m, func() tea.Msg {
				resp := aic.Suggest(provider, name, hint, params)
				return aiResponseMsg{response: resp}
			}
		}
	}

	return m, nil
}

func (m Model) updateExec(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		m.exec.mu.Lock()
		maxScroll := max(len(m.exec.lines)-5, 0)
		m.exec.mu.Unlock()
		if m.exec.scroll < maxScroll {
			m.exec.scroll++
		}
	case "down", "j":
		if m.exec.scroll > 0 {
			m.exec.scroll--
		}
	case "g":
		// jump to top
		m.exec.mu.Lock()
		m.exec.scroll = max(len(m.exec.lines)-5, 0)
		m.exec.mu.Unlock()
	case "G":
		// jump to bottom
		m.exec.scroll = 0
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	lw, rw := m.leftWidth(), m.rightWidth()
	navH, ctxH := m.navHeight(), m.ctxHeight()
	fullH := m.totalPanelHeight()

	// border styles
	focused := func(w, h int) lipgloss.Style {
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("6")).
			Width(w).Height(h)
	}
	normal := func(w, h int) lipgloss.Style {
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Width(w).Height(h)
	}

	// left column: nav on top, context on bottom
	navStyle := normal(lw, navH)
	ctxStyle := normal(lw, ctxH)
	execStyle := normal(rw, fullH)

	if m.focus == panelNav {
		navStyle = focused(lw, navH)
	} else if m.focus == panelCtx {
		ctxStyle = focused(lw, ctxH)
	} else {
		execStyle = focused(rw, fullH)
	}

	navView := navStyle.Render(m.nav.view())
	ctxView := ctxStyle.Render(m.ctx.view())
	execView := execStyle.Render(m.exec.view())

	leftColumn := lipgloss.JoinVertical(lipgloss.Left, navView, ctxView)
	panels := lipgloss.JoinHorizontal(lipgloss.Top, leftColumn, execView)

	green := lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	cyan := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

	grogu := green.Render("            .---.") + "\n" +
		green.Render("  .--._   .'     '.   _.--. ") + "\n" +
		green.Render(" / ●   '-'  ◠   ◠  '-'   ● \\") + "  " + cyan.Render("☸ tui-k8s-steward") + "\n" +
		green.Render("  \\        ( ▽ )        /") + "      " + dim.Render("Kubernetes Operations Center") + "\n" +
		green.Render("   '---.__'-(☸)-'__.---'") + "\n"

	footer := dim.Render("  tab=switch panel  q=quit  a=AI suggest  enter=select/run")

	return fmt.Sprintf("%s%s\n%s\n", grogu, panels, footer)
}

// leftWidth returns the width of the left column (navigator + context).
func (m Model) leftWidth() int {
	w := m.width
	if w < 30 {
		w = 120
	}
	return w/3 - 2
}

// rightWidth returns the width of the right column (execution).
func (m Model) rightWidth() int {
	w := m.width
	if w < 30 {
		w = 120
	}
	return w - m.leftWidth() - 5
}

// totalPanelHeight is the full height available for panels.
func (m Model) totalPanelHeight() int {
	h := m.height
	if h < 10 {
		h = 35
	}
	return h - 9 // logo 5 + footer 1 + borders/spacing 3
}

// navHeight is the top-left panel height (60% of total).
func (m Model) navHeight() int {
	total := m.totalPanelHeight()
	return total*55/100 - 1
}

// ctxHeight is the bottom-left panel height (remaining).
func (m Model) ctxHeight() int {
	total := m.totalPanelHeight()
	return total - m.navHeight() - 3 // account for borders between the two
}
