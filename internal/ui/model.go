package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	choices   []string
	cursor    int
	selected  map[int]struct{}
	submitted bool
}

func initializeModel(choices []string) model {
	return model{
		choices:   choices,
		selected:  make(map[int]struct{}),
		submitted: false,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Is it a key press?
	case tea.KeyPressMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		// These keys should exit the program.
		case "ctrl+c", "q":
			return m, tea.Quit

		// The "up" and "k" keys move the cursor up
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		// The "down" and "j" keys move the cursor down
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		// The "enter" key and the space bar toggle the selected state
		// for the item that the cursor is pointing at.
		case "space":
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		case "enter":
			m.submitted = true
			return m, tea.Quit
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}

func (m model) View() tea.View {
	// The header
	s := "What should we buy at the market?\n\n"

	// Iterate over our choices
	for i, choice := range m.choices {

		// Is the cursor pointing at this choice?
		cursor := " " // no cursor
		if m.cursor == i {
			cursor = ">" // cursor!
		}

		// Is this choice selected?
		checked := " " // not selected
		if _, ok := m.selected[i]; ok {
			checked = "x" // selected!
		}

		// Render the row
		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}

	// The footer
	s += "\nSpace: toggle, Enter: submit, q: cancel\n"

	// Send the UI for rendering
	return tea.NewView(s)
}

func SpawnSelector(branches []string) ([]string, error) {
	p := tea.NewProgram(initializeModel(branches))
	out, err := p.Run()
	if err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		return []string{}, err
	}

	m := out.(model)
	if !m.submitted {
		return []string{}, nil
	}

	var selected []string
	for i, name := range m.choices {
		if _, ok := m.selected[i]; ok {
			selected = append(selected, name)
		}
	}

	return selected, nil
}
