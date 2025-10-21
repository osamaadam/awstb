package spinner

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type CountMsg struct {
	Count int
}

type DoneMsg struct{}

type model struct {
	spinner spinner.Model
	count   int
	message string
	done    bool
}

func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		return m, nil

	case CountMsg:
		m.count = msg.Count
		return m, nil

	case DoneMsg:
		m.done = true
		return m, tea.Quit

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	default:
		return m, nil
	}
}

func (m model) View() string {
	if m.done {
		return ""
	}

	return fmt.Sprintf("\n  %s %s: %d\n", m.spinner.View(), m.message, m.count)
}

type Spinner struct {
	program *tea.Program
}

func NewSpinner(message string) *Spinner {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m := model{
		spinner: s,
		count:   0,
		message: message,
	}

	p := tea.NewProgram(m, tea.WithOutput(os.Stderr))

	return &Spinner{
		program: p,
	}
}

func (s *Spinner) Start() {
	go s.program.Run()
}

func (s *Spinner) UpdateCount(count int) {
	s.program.Send(CountMsg{Count: count})
}

func (s *Spinner) Done() {
	s.program.Send(DoneMsg{})
	s.program.Wait()
}
