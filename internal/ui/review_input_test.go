package ui

import (
	"strings"
	"testing"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/require"
)

func TestReviewEditRoundTrip(t *testing.T) {
	m, _, _, _, _ := createTestCommitWorkflowModel()
	m.phase = WorkflowPhaseReview
	m.message = "fix: original"
	m.handleEdit()
	m.textArea.SetValue("")
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("中")})
	require.Equal(t, "中", m.textArea.Value())
	m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	require.True(t, m.editing)
	require.Equal(t, "fix: original", m.message)
	m.textArea.SetValue("fix: discarded")
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.handleEdit()
	require.Equal(t, "fix: original", m.textArea.Value())
	m.textArea.SetValue("fix: saved")
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	require.False(t, m.editing)
	require.Equal(t, "fix: saved", m.message)
}

func TestReviewScopeAndUnicode(t *testing.T) {
	m, _, _, _, _ := createTestCommitWorkflowModel()
	m.phase = WorkflowPhaseReview
	m.enablePush, m.stageAll = false, false
	m.message = "feat: " + strings.Repeat("测试", 32)
	require.Contains(t, m.renderContent(), "Commit locally · Staged changes only")
	m.enablePush, m.stageAll = true, true
	require.Contains(t, m.renderContent(), "Commit and push · All changes")
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	require.True(t, utf8.ValidString(m.renderCommitContent()))
}
