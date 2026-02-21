# 🧋 Bubble Tea TUI App

A premium terminal-based bubble tea ordering application built with Golang and the [Bubble Tea](https://github.com/charmbracelet/bubbletea) framework.

## ✨ Features

- **Professional Project Structure**: Organized following Go best practices (`cmd/` and `internal/`).
- **Interactive Menu**: Browse through a vibrant list of bubble tea flavors.
- **Deep Customization**:
  - Toggle multiple toppings (Boba, Lychee Jelly, Cheese Foam, etc.).
  - Cycle through sugar and ice levels with real-time feedback.
- **Stunning Visuals**:
  - **ASCII Art Header** for a big-font feel.
  - **HSL Color Palette** and bold typography via `lipgloss`.
  - Spacious, elevated layout for a premium experience.
- **Order Summary**: Final breakdown of your drink selection and total price.

## 🚀 Getting Started

### Prerequisites

- [Go](https://go.dev/doc/install) 1.25.7 or later.

### Installation

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd bubble
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

### Usage

Run the application:
```bash
go run ./cmd/bbt
```

### Controls

- **Up/Down** or **k/j**: Navigate through lists.
- **Enter** or **Space**: Select/Toggle/Confirm options.
- **Esc** or **Backspace**: Go back to the previous screen.
- **q** or **Ctrl+C**: Quit the application.

## 🛠 Project Structure

```text
.
├── cmd/
│   └── bbt/           # Main entry point
│       └── main.go
├── internal/
│   └── ui/            # TUI Components
│       ├── model.go    # State machine
│       ├── styles.go   # Lipgloss styles
│       ├── update.go   # Input handling
│       └── view.go     # Rendering logic
├── go.mod
└── go.sum
```

## 🧪 Testing

Run the included unit tests to verify the UI logic:
```bash
go test ./internal/ui -v
```

---
Made with ❤️ by Antigravity
