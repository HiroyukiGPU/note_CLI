package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/miyaderahiroyuki/note/store"
)

type editorModel struct {
	note     *store.Note
	textarea textarea.Model
	onSave   func(*store.Note) error
	saved    bool
	quitting bool
	confirm  bool // Esc後の確認状態
	err      error
	width    int
	height   int
}

var (
	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)
	savedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")).
			Background(lipgloss.Color("235")).
			Padding(0, 1)
)

type savedMsg struct{}
type errMsg struct{ err error }

func Open(note *store.Note, onSave func(*store.Note) error) error {
	ta := textarea.New()
	ta.SetValue(note.Body)
	ta.Focus()
	ta.ShowLineNumbers = false
	ta.CharLimit = 0

	m := &editorModel{
		note:     note,
		textarea: ta,
		onSave:   onSave,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return err
	}
	if em, ok := finalModel.(*editorModel); ok && em.err != nil {
		return em.err
	}
	return nil
}

func (m *editorModel) Init() tea.Cmd {
	return textarea.Blink
}

func (m *editorModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.textarea.SetWidth(msg.Width)
		m.textarea.SetHeight(msg.Height - 2) // ステータスバー分を引く

	case tea.KeyMsg:
		if m.confirm {
			switch msg.String() {
			case "y", "Y":
				return m, tea.Quit
			case "n", "N", "esc":
				m.confirm = false
				return m, nil
			}
			return m, nil
		}

		switch msg.String() {
		case "ctrl+s":
			m.note.Body = m.textarea.Value()
			if err := m.onSave(m.note); err != nil {
				m.err = err
				return m, tea.Quit
			}
			m.saved = true
			return m, nil

		case "ctrl+q":
			m.note.Body = m.textarea.Value()
			if err := m.onSave(m.note); err != nil {
				m.err = err
				return m, tea.Quit
			}
			return m, tea.Quit

		case "esc":
			m.confirm = true
			return m, nil
		}

	case savedMsg:
		m.saved = true
	case errMsg:
		m.err = msg.err
		return m, tea.Quit
	}

	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	m.saved = false
	return m, cmd
}

func (m *editorModel) View() string {
	if m.confirm {
		return m.textarea.View() + "\n" +
			statusStyle.Render("変更を破棄して終了しますか？ (y/n)")
	}

	status := fmt.Sprintf(" %s ", m.note.Title)
	if m.saved {
		return m.textarea.View() + "\n" + savedStyle.Render(status+"[保存済み]  Ctrl+S: 保存  Ctrl+Q: 保存して終了  Esc: 破棄して終了")
	}
	return m.textarea.View() + "\n" + statusStyle.Render(status+"Ctrl+S: 保存  Ctrl+Q: 保存して終了  Esc: 破棄して終了")
}
