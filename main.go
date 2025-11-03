package main

import (
	"fmt"
	"os"
	"strings"

	textarea "github.com/charmbracelet/bubbles/textarea"
	viewport "github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	lipgloss "github.com/charmbracelet/lipgloss"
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
	history       viewport.Model
	input         textarea.Model
	messages      []chatMsg
}

type chatMsg struct {
	speaker string
	content string
}

func makeTextarea(width, height int) textarea.Model {
	ta := textarea.New()
	ta.Placeholder = "Say something..."
	ta.Focus()
	ta.CharLimit = 8192
	ta.SetWidth(width)
	ta.SetHeight(6)
	ta.ShowLineNumbers = false
	ta.Prompt = ""
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.FocusedStyle.Base = lipgloss.NewStyle().
		Padding(0).
		Margin(0).
		Border(lipgloss.Border{}).
		Foreground(lipgloss.Color("15")).
		Background(lipgloss.Color("0"))
	ta.FocusedStyle.Placeholder = lipgloss.NewStyle().
		Padding(0).
		Margin(0).
		Border(lipgloss.Border{}).
		Foreground(lipgloss.Color("8")).
		Background(lipgloss.Color("0"))
	return ta
}

func initialModel() model {
	ta := makeTextarea(1, 1)
	vp := viewport.New(1, 1)
	vp.SetContent("")
	return model{
		history:  vp,
		input:    ta,
		messages: []chatMsg{},
	}
}

// Init
func (m model) Init() tea.Cmd {
	return textarea.Blink
}

// Update
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.MouseMsg:
		switch msg.Type {
		case tea.MouseWheelUp:
			m.history.LineUp(3)
		case tea.MouseWheelDown:
			m.history.LineDown(3)
		}

	case tea.KeyMsg:
		switch {
		case msg.Type == tea.KeyPgUp:
			m.history.LineUp(m.history.Height / 2)
		case msg.Type == tea.KeyPgDown:
			m.history.LineDown(m.history.Height / 2)
		case msg.Type == tea.KeyCtrlC:
			return m, tea.Quit
		case msg.Type == tea.KeyEnter && msg.Alt:
			content := strings.TrimSpace(m.input.Value())
			if content == "" {
				return m, nil
			}
			m.messages = append(
				m.messages,
				chatMsg{"user", content},
				chatMsg{"bot", fakeReply(content)},
			)
			m.history.SetContent(m.renderHistory())
			m.history.GotoBottom()

			m.input.SetValue("")
			m.input.Focus()
			m.recalcHeights()
			m.history.SetContent(m.renderHistory())
			m.history.GotoBottom()
			return m, nil
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		promptWidth := lipgloss.Width("> ")
		sendWidth := lipgloss.Width("  ALT+ENTER")
		avail := (m.width - 4) - (promptWidth + sendWidth)
		if avail < 1 {
			avail = 1
		}

		m.input.SetWidth(avail)
		m.recalcHeights()
		m.history.SetContent(m.renderHistory())
		m.history.GotoBottom()

		// trigger a redraw for the new width
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(nil)
		return m, cmd
	}

	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// View
func (m model) View() string {
	header := lipgloss.NewStyle().
		Foreground(lipgloss.Color("7")).Bold(true).
		Render(" GOLLMCHAT ")

	history := borderStyle.Copy().
		Width(m.width - 2). // keep consistent frame width
		Render(m.history.View())

	prompt := lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Render("> ")
	sendkey := lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("  ALT+ENTER")

	// measure components
	promptWidth := lipgloss.Width(prompt)
	sendWidth := lipgloss.Width(sendkey)

	// compute remaining internal width for the textarea
	// border eats 2 (sides), padding adds 2 more (we set 0,1)
	usable := m.width - 2 - 2
	avail := usable - (promptWidth + sendWidth)
	if avail < 1 {
		avail = 1
	}

	if m.input.Width() != avail {
		m.input.SetWidth(avail)
	}

	taView := m.input.View()
	row := lipgloss.JoinHorizontal(lipgloss.Top, prompt, taView, sendkey)

	// match history width exactly
	inputBox := borderStyle.Copy().
		Width(m.width - 2).
		Render(row)

	return lipgloss.JoinVertical(lipgloss.Left, header, history, inputBox)
}

func fakeReply(s string) string {
	return fmt.Sprintf("hmm... you said “%s“? neat.", s)
}

func (m model) renderHistory() string {
	lines := make([]string, len(m.messages))
	for i, msg := range m.messages {
		lines[i] = renderMessage(m.history.Width, msg.speaker, msg.content)
	}
	return strings.Join(lines, "\n")
}

func renderMessage(width int, speaker, content string) string {
	innerWidth := int(float64(width)*0.66) - 7
	if innerWidth < 20 {
		innerWidth = width - 7
	}
	wrapped := smartWrap(content, innerWidth)
	var msg string
	if speaker == "user" {
		msg = userStyle.Render(wrapped)
		return lipgloss.NewStyle().Width(width).Align(lipgloss.Right).Render(msg)
	}
	msg = botStyle.Render(wrapped)
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Left).Render(msg)
}

func (m *model) recalcHeights() {
	hdrSize := 5
	if m.height <= 0 {
		return
	}
	inH := m.input.Height()
	if inH < 1 {
		inH = 1
	}
	if inH > 6 {
		inH = 6
	}
	newHistH := m.height - (inH + hdrSize)
	if newHistH < 5 {
		newHistH = 5
	}
	m.history.Height = newHistH
	m.history.Width = m.width - 2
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
		for ; i < len(runes) && lineLen < limit; i++ {
			if runes[i] == ' ' || runes[i] == '\t' {
				lastSpace = i
			}
			lineLen++
		}
		end := i
		if end < len(runes) && lastSpace > start {
			end = lastSpace
			i = lastSpace + 1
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
	result := out.String()
	if strings.HasSuffix(result, "\n") {
		result = result[:len(result)-1]
	}
	return result
}

func main() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen(), tea.WithMouseAllMotion())
	if _, err := p.Run(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
