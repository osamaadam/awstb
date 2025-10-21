package progress

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

type ProgressMsg struct {
	Current int
	Total   int
}

type DoneMsg struct{}

type model struct {
	progress progress.Model
	current  int
	total    int
	done     bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		return m, nil

	case ProgressMsg:
		m.current = msg.Current
		m.total = msg.Total
		if m.current >= m.total {
			m.done = true
			return m, tea.Quit
		}
		return m, nil

	case DoneMsg:
		m.done = true
		return m, tea.Quit

	case tea.WindowSizeMsg:
		m.progress.Width = msg.Width - 4
		if m.progress.Width > 80 {
			m.progress.Width = 80
		}
		return m, nil

	default:
		return m, nil
	}
}

func (m model) View() string {
	if m.done {
		return ""
	}

	percent := 0.0
	if m.total > 0 {
		percent = float64(m.current) / float64(m.total)
	}

	pad := strings.Repeat(" ", 2)
	return "\n" +
		pad + m.progress.ViewAs(percent) + "\n" +
		pad + helpStyle.Render(fmt.Sprintf("%d/%d", m.current, m.total)) + "\n"
}

type ProgressTracker struct {
	program *tea.Program
}

func NewProgressTracker(total int, description string) *ProgressTracker {
	prog := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(80),
	)

	m := model{
		progress: prog,
		current:  0,
		total:    total,
	}

	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))

	return &ProgressTracker{
		program: p,
	}
}

func (pt *ProgressTracker) Start() {
	go pt.program.Run()
}

func (pt *ProgressTracker) Update(current int, total int) {
	pt.program.Send(ProgressMsg{Current: current, Total: total})
}

func (pt *ProgressTracker) Done() {
	pt.program.Send(DoneMsg{})
	pt.program.Wait()
}
