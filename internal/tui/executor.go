package tui

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// executor is Panel 3: runs commands and displays output.
type executor struct {
	lines    []string
	cmdLine  string // the command string being run
	running  bool
	exitCode int
	hasRun   bool
	width    int
	height   int
	scroll   int // scroll offset from bottom (0 = pinned to bottom)
	started  time.Time
	elapsed  time.Duration
	outCh    chan string // channel for streaming lines back to Bubble Tea
	mu       sync.Mutex
}

func newExecutor() executor {
	return executor{}
}

// execDoneMsg is sent when command execution finishes.
type execDoneMsg struct {
	exitCode int
	elapsed  time.Duration
}

// execLineMsg is sent for each new line of output (streamed).
type execLineMsg struct {
	line string
}

// waitForLine returns a tea.Cmd that waits for the next line from the channel.
func (e *executor) waitForLine() tea.Cmd {
	return func() tea.Msg {
		line, ok := <-e.outCh
		if !ok {
			return nil // channel closed, execDoneMsg handles final state
		}
		return execLineMsg{line: line}
	}
}

func (e *executor) runCommand(cmd *exec.Cmd) tea.Cmd {
	e.mu.Lock()
	e.lines = nil
	e.running = true
	e.hasRun = true
	e.exitCode = 0
	e.scroll = 0
	e.cmdLine = strings.Join(cmd.Args, " ")
	e.started = time.Now()
	e.elapsed = 0
	e.outCh = make(chan string, 100)
	e.mu.Unlock()

	ch := e.outCh
	startTime := e.started

	// background goroutine: run command, push lines to channel, then close & send done
	runCmd := func() tea.Msg {
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			ch <- fmt.Sprintf("  [error] failed to capture output: %v", err)
			close(ch)
			return execDoneMsg{exitCode: 1, elapsed: time.Since(startTime)}
		}
		cmd.Stderr = cmd.Stdout // merge stderr

		if err := cmd.Start(); err != nil {
			ch <- fmt.Sprintf("  [error] %v", err)
			close(ch)
			return execDoneMsg{exitCode: 1, elapsed: time.Since(startTime)}
		}

		scanner := bufio.NewScanner(io.Reader(stdout))
		for scanner.Scan() {
			ch <- scanner.Text()
		}

		code := 0
		if err := cmd.Wait(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				code = exitErr.ExitCode()
			} else {
				code = 1
			}
		}

		close(ch)
		return execDoneMsg{exitCode: code, elapsed: time.Since(startTime)}
	}

	// batch: start the command AND start listening for first line
	return tea.Batch(runCmd, e.waitForLine())
}

func (e *executor) addLine(line string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.lines = append(e.lines, line)
}

func (e *executor) view() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("1"))
	outputStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("7"))
	cmdStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	successStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("2"))
	failStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("1"))
	dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	scrollStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("5"))
	lineNumStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

	var b strings.Builder
	b.WriteString(titleStyle.Render("  EXECUTION") + "\n")
	b.WriteString(dimStyle.Render("  ──────────────") + "\n")

	if !e.hasRun {
		b.WriteString("\n")
		b.WriteString(dimStyle.Render("  No command has been run yet.") + "\n")
		b.WriteString(dimStyle.Render("  Select a command from the navigator") + "\n")
		b.WriteString(dimStyle.Render("  and press enter to run it.") + "\n")
		return b.String()
	}

	e.mu.Lock()
	lines := make([]string, len(e.lines))
	copy(lines, e.lines)
	running := e.running
	exitCode := e.exitCode
	cmdLine := e.cmdLine
	elapsed := e.elapsed
	if running {
		elapsed = time.Since(e.started)
	}
	e.mu.Unlock()

	// command header
	b.WriteString(headerStyle.Render("  Command:") + "\n")
	b.WriteString(cmdStyle.Render(fmt.Sprintf("  $ %s", cmdLine)) + "\n")
	b.WriteString(dimStyle.Render(fmt.Sprintf("  ──── output (%d lines, %s) ────", len(lines), fmtDuration(elapsed))) + "\n")

	// viewport: header takes 5 lines, status takes 2, scroll hints 1 each
	maxLines := max(e.height-10, 4)
	totalLines := len(lines)

	// calculate visible window
	end := totalLines - e.scroll
	if end > totalLines {
		end = totalLines
	}
	if end < 0 {
		end = 0
	}
	start := end - maxLines
	if start < 0 {
		start = 0
	}

	// scroll indicator top
	if start > 0 {
		b.WriteString(scrollStyle.Render(fmt.Sprintf("  ▲ %d more lines above", start)) + "\n")
	}

	// render visible lines with line numbers
	for i, line := range lines[start:end] {
		lineNo := start + i + 1
		num := lineNumStyle.Render(fmt.Sprintf(" %3d│", lineNo))
		b.WriteString(num + outputStyle.Render(line) + "\n")
	}

	// scroll indicator bottom
	remaining := totalLines - end
	if remaining > 0 {
		b.WriteString(scrollStyle.Render(fmt.Sprintf("  ▼ %d more lines below", remaining)) + "\n")
	}

	// status bar
	b.WriteString("\n")
	if running {
		b.WriteString(dimStyle.Render(fmt.Sprintf("  ⟳ running... (%s)", fmtDuration(elapsed))))
	} else {
		if exitCode == 0 {
			b.WriteString(successStyle.Render(fmt.Sprintf("  ✓ completed (exit 0) — %s", fmtDuration(elapsed))))
		} else {
			b.WriteString(failStyle.Render(fmt.Sprintf("  ✗ failed (exit %d) — %s", exitCode, fmtDuration(elapsed))))
		}
		if totalLines == 0 {
			b.WriteString("\n" + dimStyle.Render("  (no output produced)"))
		}
	}

	if totalLines > maxLines {
		b.WriteString("\n" + dimStyle.Render("  ↑↓=scroll  g=top  G=bottom"))
	}

	return b.String()
}

func fmtDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	m := int(d.Minutes())
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%dm%ds", m, s)
}
