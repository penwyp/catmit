package workflow

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadCommitStreamRejectsBufferedFailure(t *testing.T) {
	failure := errors.New("provider disconnected")
	for range 50 {
		contents := make(chan string, 1)
		contents <- "feat: valid looking but partial message"
		close(contents)
		failures := make(chan error, 1)
		failures <- failure
		close(failures)
		message, err := readCommitStream(context.Background(), contents, failures)
		require.ErrorIs(t, err, failure)
		require.Empty(t, message)
	}
}
