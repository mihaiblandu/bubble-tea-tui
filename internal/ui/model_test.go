package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestInitialModel(t *testing.T) {
	m := InitialModel()
	if m.CurrentView != "flavor" {
		t.Errorf("expected view 'flavor', got %s", m.CurrentView)
	}
	if len(m.Flavors) == 0 {
		t.Error("expected flavors to be populated")
	}
}

func TestFlavorSelection(t *testing.T) {
	m := InitialModel()

	// Select second flavor (Matcha)
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m = m2.(Model)

	if m.Cursor != 1 {
		t.Errorf("expected cursor 1, got %d", m.Cursor)
	}

	// Confirm selection
	m3, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = m3.(Model)

	if m.CurrentView != "customization" {
		t.Errorf("expected view 'customization', got %s", m.CurrentView)
	}
	if m.SelectedFlavor != "Matcha Milk Tea" {
		t.Errorf("expected flavor 'Matcha Milk Tea', got %s", m.SelectedFlavor)
	}
}
