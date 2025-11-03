package main

import (
	"fmt"
	"os"
	"strings"
)

import (
	textinput "github.com/charmbracelet/bubbles/textinput"
	viewport "github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	borderStyle = lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("8")).
		Padding(0, 1)

	userStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		Padding(0, 1).
		Margin(0, 2, 0, 0).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("4"))

	botStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("15")).
		Padding(0, 1).
		Margin(0, 2, 0, 0).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("8"))
)

type model struct {
	width, height int
	history viewport.Model
	input textinput.Model
	messages []chatMsg
}

type chatMsg struct {
	speaker string
	content string
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Say something..."
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 80

	ti.PromptStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("7"))
	
	ti.PlaceholderStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("8"))

	ti.TextStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("15"))

	ti.CursorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("0"))

	vp := viewport.New(80, 20)
	vp.SetContent("")

	return model{
		history: vp,
		input: ti,
		messages: []chatMsg{},
	}
}

// Init
func (m model) Init() tea.Cmd {
	return textinput.Blink
}

// Update
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg: // keypress event
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "enter": // grab input text, append "you" and "bot" labels
			content := strings.TrimSpace(m.input.Value())
			if content == "" {
				return m, nil
			}
			m.messages = append( m.messages,
				chatMsg{"user", content},
				chatMsg{"bot", fakeReply(content)},
			)
			m.history.SetContent(m.renderHistory()) // set viewport's visible text
			m.history.GotoBottom()
			m.input.SetValue("") // clear input box
			return m, nil
		}
	case tea.WindowSizeMsg: // window resize event
		m.width = msg.Width
		m.height = msg.Height

		w := m.width

		m.history.Width = w - 2
		m.history.Height = m.height - 6

		m.history.SetContent(m.renderHistory())
		m.history.GotoBottom()
		return m, nil
	}

	// let textinput component handle all other messages
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// View
func (m model) View() string {
	header := lipgloss.NewStyle().
		Foreground(lipgloss.Color("7")).
		Bold(true).
		Render("\n GOLLMCHAT ")

	history := borderStyle.Copy().
		Width(m.history.Width).
		Render(m.history.View())

	input := borderStyle.Copy().
		Width(m.history.Width).
		Render(m.input.View())

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		history,
		input,
	)
}

// Fake Bot Reply
func fakeReply(s string) string {
	return fmt.Sprintf("Hmm... you said “%s“? neat.", s)
}

func (m model) renderHistory() string {
	lines := make([]string, len(m.messages))
	for i, msg := range m.messages {
		lines[i] = renderMessage(m.history.Width, msg.speaker, msg.content)
	}
	return strings.Join(lines, "\n")
}

func renderMessage(width int, speaker, content string) string {
    innerWidth := int(float64(width) * 0.66) - 7
    if innerWidth < 20 {
        innerWidth = width - 7
    }

    wrapped := smartWrap(content, innerWidth)

	var msg string
	if speaker == "user" {
		msg = userStyle.Render(wrapped)
		return lipgloss.NewStyle().
			Width(width).
			Align(lipgloss.Right).
			Render(msg)
	}
	msg = botStyle.Render(wrapped)
	return lipgloss.NewStyle().
		Width(width).
		Align(lipgloss.Left).
		Render(msg)
}

func smartWrap(s string, limit int) string {
	if limit <= 0 {
		return s
	}

	runes := []rune(s)
	var out strings.Builder

	for i := 0; i < len(runes); {
		lineLen := 0
		lastSpace := -1
		start := i

		// collect up to the limit
		for ; i < len(runes) && lineLen < limit; i++ {
			if runes[i] == ' ' || runes[i] == '\t' {
				lastSpace = i
			}
			lineLen++
		}

		end := i
		if end < len(runes) && lastSpace > start {
			end = lastSpace
			i = lastSpace + 1 // skip the space
		}

		segment := string(runes[start:end])
		trimmed := strings.TrimRight(segment, " \t")

		if i < len(runes) && lastSpace == -1 {
			out.WriteString(trimmed)
			out.WriteString("-\n")
		} else {
			out.WriteString(trimmed)
			out.WriteRune('\n')
		}
	}

	// chop one trailing newline if present
	result := out.String()
	if strings.HasSuffix(result, "\n") {
		result = result[:len(result)-1]
	}
	return result
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
