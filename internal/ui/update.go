package ui

import tea "github.com/charmbracelet/bubbletea"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.Quitting = true
			return m, tea.Quit

		case "up", "k":
			if m.CurrentView == "flavor" {
				if m.Cursor > 0 {
					m.Cursor--
				}
			} else if m.CurrentView == "customization" {
				if m.ToppingCursor > 0 {
					m.ToppingCursor--
				}
			}

		case "down", "j":
			if m.CurrentView == "flavor" {
				if m.Cursor < len(m.Flavors)-1 {
					m.Cursor++
				}
			} else if m.CurrentView == "customization" {
				if m.ToppingCursor < len(m.Toppings)+2 { // +2 for sugar and ice rows
					m.ToppingCursor++
				}
			}

		case "enter", " ":
			if m.CurrentView == "flavor" {
				m.SelectedFlavor = m.Flavors[m.Cursor]
				m.CurrentView = "customization"
				m.ToppingCursor = 0
			} else if m.CurrentView == "customization" {
				if m.ToppingCursor < len(m.Toppings) {
					// Toggle topping
					if _, ok := m.SelectedToppings[m.ToppingCursor]; ok {
						delete(m.SelectedToppings, m.ToppingCursor)
					} else {
						m.SelectedToppings[m.ToppingCursor] = struct{}{}
					}
				} else if m.ToppingCursor == len(m.Toppings) {
					// Cycle Sugar
					m.SelectedSugar = (m.SelectedSugar + 1) % len(m.SugarLevels)
				} else if m.ToppingCursor == len(m.Toppings)+1 {
					// Cycle Ice
					m.SelectedIce = (m.SelectedIce + 1) % len(m.IceLevels)
				} else if m.ToppingCursor == len(m.Toppings)+2 {
					// Confirm
					m.CurrentView = "summary"
				}
			} else if m.CurrentView == "summary" {
				return m, tea.Quit
			}

		case "esc", "backspace":
			if m.CurrentView == "customization" {
				m.CurrentView = "flavor"
			} else if m.CurrentView == "summary" {
				m.CurrentView = "customization"
			}
		}
	}

	return m, nil
}
