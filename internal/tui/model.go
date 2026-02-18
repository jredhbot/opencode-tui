package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/google/uuid"
	"github.com/jredhbot/opencode-tui/internal/kafka"
)

// MessageSender defines the interface for sending messages
type MessageSender interface {
	Send(ctx context.Context, msg kafka.Message) error
}

// Config holds TUI configuration
type Config struct {
	SessionID     string
	UserID        string
	Sender        MessageSender
	Placeholder   string
	InitialHeight int
	MaxHeight     int
}

// Model represents the TUI state
type Model struct {
	textarea  textarea.Model
	sessionID string
	userID    string
	sender    MessageSender
	messages  []string
	err       error
	maxHeight int
	quitting  bool
}

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

type sentMsg struct{}

// New creates a new TUI model
func New(cfg Config) Model {
	ta := textarea.New()
	ta.Placeholder = cfg.Placeholder
	if cfg.Placeholder == "" {
		ta.Placeholder = "Type your message... (Enter to send, Ctrl+C to quit)"
	}
	ta.Focus()
	ta.CharLimit = 0
	ta.SetHeight(cfg.InitialHeight)
	if cfg.InitialHeight == 0 {
		ta.SetHeight(3)
	}

	// Enable word-based navigation and proper cursor movement
	ta.ShowLineNumbers = false

	sessionID := cfg.SessionID
	if sessionID == "" {
		sessionID = uuid.New().String()
	}

	maxHeight := cfg.MaxHeight
	if maxHeight == 0 {
		maxHeight = 20
	}

	return Model{
		textarea:  ta,
		sessionID: sessionID,
		userID:    cfg.UserID,
		sender:    cfg.Sender,
		messages:  []string{},
		maxHeight: maxHeight,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return textarea.Blink
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.quitting = true
			return m, tea.Quit

		case tea.KeyEnter:
			if msg.Alt {
				// Alt+Enter inserts newline (default textarea behavior)
				break
			}
			// Regular Enter sends the message
			content := strings.TrimSpace(m.textarea.Value())
			if content != "" {
				return m, m.sendMessage(content)
			}
			return m, nil
		}

	case sentMsg:
		m.messages = append(m.messages, fmt.Sprintf("✓ Sent at %s", time.Now().Format("15:04:05")))
		m.textarea.Reset()
		m.textarea.SetHeight(3) // Reset to initial height

	case errMsg:
		m.err = msg.err
		return m, nil
	}

	// Update textarea and adjust height based on content
	m.textarea, cmd = m.textarea.Update(msg)
	cmds = append(cmds, cmd)

	// Auto-expand textarea based on line count
	lines := strings.Count(m.textarea.Value(), "\n") + 1
	newHeight := min(lines+2, m.maxHeight) // +2 for padding
	if newHeight != m.textarea.Height() {
		m.textarea.SetHeight(newHeight)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) sendMessage(content string) tea.Cmd {
	return func() tea.Msg {
		msg := kafka.Message{
			Content:   content,
			Timestamp: time.Now(),
			SessionID: m.sessionID,
			UserID:    m.userID,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := m.sender.Send(ctx, msg); err != nil {
			return errMsg{err}
		}

		return sentMsg{}
	}
}

// View renders the TUI
func (m Model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	var b strings.Builder

	// Header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		PaddingBottom(1)
	b.WriteString(headerStyle.Render("OpenCode Chat"))
	b.WriteString("\n")

	// Session info
	infoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Italic(true)
	b.WriteString(infoStyle.Render(fmt.Sprintf("Session: %s", m.sessionID[:8]+"...")))
	b.WriteString("\n\n")

	// Recent messages
	if len(m.messages) > 0 {
		msgStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("70")).
			PaddingBottom(1)
		recentCount := min(len(m.messages), 5)
		for i := len(m.messages) - recentCount; i < len(m.messages); i++ {
			b.WriteString(msgStyle.Render(m.messages[i]))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Textarea
	b.WriteString(m.textarea.View())
	b.WriteString("\n\n")

	// Error display
	if m.err != nil {
		errStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)
		b.WriteString(errStyle.Render(fmt.Sprintf("Error: %v", m.err)))
		b.WriteString("\n")
	}

	// Help text
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))
	b.WriteString(helpStyle.Render("Enter: send • Alt+Enter: new line • Ctrl+C: quit"))

	return b.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
