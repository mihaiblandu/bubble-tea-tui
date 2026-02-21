package ui

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	if m.Quitting {
		return "Thanks for ordering! See you soon! 🍵\n"
	}

	var s strings.Builder

	asciiTitle := "  ____        _     _     _         _____            \n" +
		" |  _ \\      | |   | |   | |       |_   _|           \n" +
		" | |_) |_   _| |__ | |__ | | ___     | | ___  __ _ \n" +
		" |  _ <| | | | '_ \\| '_ \\| |/ _ \\    | |/ _ \\/ _` |\n" +
		" | |_) | |_| | |_) | |_) | |  __/    | |  __/ (_| |\n" +
		" |____/ \\__,_|_.__/|_.__/|_|\\___|    \\_/\\___|\\__,_|"

	s.WriteString(TitleStyle.Render(asciiTitle))
	s.WriteString("\n\n")

	switch m.CurrentView {
	case "flavor":
		s.WriteString("Choose your flavor:\n\n")
		for i, flavor := range m.Flavors {
			cursor := " "
			if m.Cursor == i {
				cursor = ">"
				s.WriteString(SelectedItemStyle.Render(fmt.Sprintf("%s %s", cursor, flavor)))
			} else {
				s.WriteString(ItemStyle.Render(fmt.Sprintf("%s %s", cursor, flavor)))
			}
			s.WriteString("\n")
		}
		s.WriteString(HelpStyle.Render("\n(esc to exit • enter to select)"))

	case "customization":
		s.WriteString(fmt.Sprintf("Customizing: %s\n\n", m.SelectedFlavor))

		s.WriteString("Toppings (space to toggle):\n")
		for i, topping := range m.Toppings {
			cursor := " "
			checked := "[ ]"
			if _, ok := m.SelectedToppings[i]; ok {
				checked = "[x]"
			}

			if m.ToppingCursor == i {
				cursor = ">"
				s.WriteString(SelectedItemStyle.Render(fmt.Sprintf("%s %s %s", cursor, checked, topping)))
			} else {
				s.WriteString(ItemStyle.Render(fmt.Sprintf("%s %s %s", cursor, checked, topping)))
			}
			s.WriteString("\n")
		}

		s.WriteString("\nLevel settings (enter to cycle):\n")

		// Sugar Level
		sugarIdx := len(m.Toppings)
		cursor := " "
		if m.ToppingCursor == sugarIdx {
			cursor = ">"
			s.WriteString(SelectedItemStyle.Render(fmt.Sprintf("%s Sugar: %s", cursor, m.SugarLevels[m.SelectedSugar])))
		} else {
			s.WriteString(ItemStyle.Render(fmt.Sprintf("%s Sugar: %s", cursor, m.SugarLevels[m.SelectedSugar])))
		}
		s.WriteString("\n")

		// Ice Level
		iceIdx := len(m.Toppings) + 1
		cursor = " "
		if m.ToppingCursor == iceIdx {
			cursor = ">"
			s.WriteString(SelectedItemStyle.Render(fmt.Sprintf("%s Ice: %s", cursor, m.IceLevels[m.SelectedIce])))
		} else {
			s.WriteString(ItemStyle.Render(fmt.Sprintf("%s Ice: %s", cursor, m.IceLevels[m.SelectedIce])))
		}
		s.WriteString("\n")

		// Confirm
		confirmIdx := len(m.Toppings) + 2
		cursor = " "
		if m.ToppingCursor == confirmIdx {
			cursor = ">"
			s.WriteString(SelectedItemStyle.Render(fmt.Sprintf("%s [ COMPLETE ORDER ]", cursor)))
		} else {
			s.WriteString(ItemStyle.Render(fmt.Sprintf("%s [ COMPLETE ORDER ]", cursor)))
		}
		s.WriteString("\n")

		s.WriteString(HelpStyle.Render("\n(esc to go back • q to quit)"))

	case "summary":
		var toppingsList []string
		for i := range m.SelectedToppings {
			toppingsList = append(toppingsList, m.Toppings[i])
		}
		if len(toppingsList) == 0 {
			toppingsList = append(toppingsList, "None")
		}

		content := fmt.Sprintf(
			"Flavor: %s\nToppings: %s\nSugar: %s\nIce: %s\n\nTotal: $6.50",
			m.SelectedFlavor,
			strings.Join(toppingsList, ", "),
			m.SugarLevels[m.SelectedSugar],
			m.IceLevels[m.SelectedIce],
		)

		s.WriteString("Order Summary:\n")
		s.WriteString(CardStyle.Render(content))
		s.WriteString(HelpStyle.Render("\n\n(enter to finish • esc to go back)"))
	}

	return s.String()
}
