package ui

import tea "github.com/charmbracelet/bubbletea"

type Model struct {
	Flavors     []string
	Toppings    []string
	SugarLevels []string
	IceLevels   []string

	Cursor        int
	ToppingCursor int

	SelectedFlavor   string
	SelectedToppings map[int]struct{}
	SelectedSugar    int
	SelectedIce      int

	CurrentView string // "flavor", "customization", "summary"
	Quitting    bool
}

func InitialModel() Model {
	return Model{
		Flavors:     []string{"Classic Milk Tea", "Matcha Milk Tea", "Brown Sugar Boba", "Taro Milk Tea", "Mango Fruit Tea", "Strawberry Green Tea"},
		Toppings:    []string{"Tapioca Pearls (Boba)", "Lychee Jelly", "Grass Jelly", "Cheese Foam", "Pudding"},
		SugarLevels: []string{"0%", "25%", "50%", "75%", "100%"},
		IceLevels:   []string{"No Ice", "Less Ice", "Regular Ice", "Extra Ice"},

		SelectedToppings: make(map[int]struct{}),
		CurrentView:      "flavor",
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}
