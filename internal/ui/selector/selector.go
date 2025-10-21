package selector

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle        = lipgloss.NewStyle().MarginLeft(2)
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	checkedItemStyle  = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("42"))
	paginationStyle   = list.DefaultStyles().PaginationStyle.PaddingLeft(4)
	helpStyle         = list.DefaultStyles().HelpStyle.PaddingLeft(4).PaddingBottom(1)
)

// Item represents a selectable item with an ID and display name
type Item struct {
	ID   string
	Name string
}

func (i Item) FilterValue() string { return i.Name }

type itemDelegate struct {
	selected map[string]bool
}

func (d itemDelegate) Height() int                             { return 1 }
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(Item)
	if !ok {
		return
	}

	prefix := " "
	if d.selected != nil && d.selected[i.ID] {
		prefix = "✓"
	}

	str := fmt.Sprintf("%s %s", prefix, i.Name)

	fn := itemStyle.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return selectedItemStyle.Render("→ " + s[0])
		}
	} else if d.selected != nil && d.selected[i.ID] {
		fn = checkedItemStyle.Render
	}

	fmt.Fprint(w, fn(str))
}

type model struct {
	list        list.Model
	choice      *Item
	choices     []string
	selected    map[string]bool
	multiSelect bool
	quitting    bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		return m, nil

	case tea.KeyMsg:
		switch keypress := msg.String(); keypress {
		case "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case " ":
			if m.multiSelect {
				i, ok := m.list.SelectedItem().(Item)
				if ok {
					if m.selected[i.ID] {
						delete(m.selected, i.ID)
					} else {
						m.selected[i.ID] = true
					}
				}
				return m, nil
			}

		case "enter":
			if m.multiSelect {
				for id := range m.selected {
					m.choices = append(m.choices, id)
				}
				return m, tea.Quit
			} else {
				i, ok := m.list.SelectedItem().(Item)
				if ok {
					m.choice = &i
				}
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.choice != nil || len(m.choices) > 0 {
		return ""
	}
	if m.quitting {
		return ""
	}
	help := "\n"
	if m.multiSelect {
		help = "\nPress Space to select/deselect, Enter to confirm\n"
	}
	return "\n" + m.list.View() + help
}

// Select displays an interactive list selector and returns the selected item's ID.
// Returns an error if the user cancels the selection (Ctrl+C) or if no items are provided.
func Select(title string, items []Item) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("no items to select from")
	}

	listItems := make([]list.Item, len(items))
	for i, item := range items {
		listItems[i] = item
	}

	const defaultWidth = 80
	const listHeight = 14

	l := list.New(listItems, itemDelegate{}, defaultWidth, listHeight)
	l.Title = title
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle
	l.Styles.HelpStyle = helpStyle

	m := model{list: l, multiSelect: false}

	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return "", fmt.Errorf("error running selector: %w", err)
	}

	if m := finalModel.(model); m.choice != nil {
		return m.choice.ID, nil
	}

	return "", fmt.Errorf("selection cancelled")
}

// SelectMultiple displays an interactive list selector allowing multiple selections
// and returns the selected item IDs. Use spacebar to toggle selections, Enter to confirm.
func SelectMultiple(title string, items []Item) ([]string, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("no items to select from")
	}

	listItems := make([]list.Item, len(items))
	for i, item := range items {
		listItems[i] = item
	}

	const defaultWidth = 80
	const listHeight = 14

	selected := make(map[string]bool)
	delegate := itemDelegate{selected: selected}

	l := list.New(listItems, delegate, defaultWidth, listHeight)
	l.Title = title
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle
	l.Styles.HelpStyle = helpStyle

	m := model{
		list:        l,
		selected:    selected,
		multiSelect: true,
	}

	p := tea.NewProgram(m)
	finalModel, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("error running selector: %w", err)
	}

	if m := finalModel.(model); len(m.choices) > 0 {
		return m.choices, nil
	}

	return nil, fmt.Errorf("selection cancelled")
}
