package operations

import (
	"context"
	"errors"
	"testing"

	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
	"github.com/stretchr/testify/assert"
	"k8s.io/utils/clock"
)

func TestPauseAction(t *testing.T) {
	called := false
	op := pauseOperation(func() error {
		called = true
		return nil
	})
	output, err := op.Execute(context.Background(), enginecontext.EmptyContext(clock.RealClock{}))
	assert.NoError(t, err)
	assert.Nil(t, output)
	assert.True(t, called)

	_, err = pauseOperation(nil).Execute(context.Background(), enginecontext.EmptyContext(clock.RealClock{}))
	assert.ErrorContains(t, err, "interactive input")

	inputErr := errors.New("input closed")
	_, err = pauseOperation(func() error { return inputErr }).Execute(context.Background(), enginecontext.EmptyContext(clock.RealClock{}))
	assert.ErrorIs(t, err, inputErr)
}
