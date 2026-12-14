package ui

import (
	"context"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCommitWorkflowCtrlCWaitsForGit(t *testing.T) {
	model, _, _, _, committer := createTestCommitWorkflowModel()
	model.stageAll = false
	started := make(chan context.Context, 1)
	release := make(chan struct{}, 1)
	defer close(release)
	committer.On("Commit", mock.Anything, model.message).Run(func(args mock.Arguments) {
		started <- args.Get(0).(context.Context)
		<-release
	}).Return(nil).Once()

	_, commit := model.Update(startCommitPhaseMsg{})
	require.NotNil(t, commit)
	completed := make(chan tea.Msg, 1)
	go func() { completed <- commit() }()

	var commitCtx context.Context
	select {
	case commitCtx = <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("commit did not start")
	}
	_, quit := model.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	require.Nil(t, quit)
	require.False(t, model.done)
	require.ErrorIs(t, commitCtx.Err(), context.Canceled)

	release <- struct{}{}
	select {
	case msg := <-completed:
		_, quit = model.Update(msg)
	case <-time.After(5 * time.Second):
		t.Fatal("commit did not finish")
	}
	require.True(t, model.done)
	require.NotNil(t, quit)
	require.IsType(t, tea.QuitMsg{}, quit())
	require.ErrorIs(t, model.err, context.Canceled)
}

func TestCommitWorkflowCtrlCWaitsForPush(t *testing.T) {
	model, _, _, _, committer := createTestCommitWorkflowModel()
	committer.On("Push", mock.Anything).Run(func(args mock.Arguments) {
		require.ErrorIs(t, args.Get(0).(context.Context).Err(), context.Canceled)
	}).Return(context.Canceled).Once()

	_, push := model.Update(delayedPushMsg{})
	_, quit := model.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	require.Nil(t, quit)
	require.False(t, model.done)
	_, quit = model.Update(push())
	require.True(t, model.done)
	require.IsType(t, tea.QuitMsg{}, quit())
	require.ErrorIs(t, model.err, context.Canceled)
}
