package operations

import (
	"context"
	"errors"

	"github.com/kyverno/chainsaw/pkg/engine/outputs"
	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
)

type pauseAction struct {
	resume func() error
}

func (o pauseAction) Execute(_ context.Context, _ enginecontext.TestContext) (outputs.Outputs, error) {
	if o.resume == nil {
		return nil, errors.New("pause requires interactive input")
	}
	return nil, o.resume()
}

func pauseOperation(resume func() error) Operation {
	return pauseAction{resume: resume}
}
