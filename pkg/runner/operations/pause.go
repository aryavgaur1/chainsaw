package operations

import (
	"context"
	"errors"
	"fmt"

	"github.com/kyverno/chainsaw/pkg/engine/outputs"
	"github.com/kyverno/chainsaw/pkg/logging"
	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
	"github.com/kyverno/pkg/ext/output/color"
)

type pauseAction struct {
	resume func() error
}

func (o pauseAction) Execute(ctx context.Context, _ enginecontext.TestContext) (_ outputs.Outputs, err error) {
	defer func() {
		if err != nil {
			logging.Log(ctx, logging.Pause, logging.ErrorStatus, nil, color.BoldRed, logging.ErrSection(err))
		}
	}()
	if o.resume == nil {
		return nil, errors.New("pause requires interactive input")
	}
	if err := o.resume(); err != nil {
		return nil, fmt.Errorf("read pause input: %w", err)
	}
	return nil, nil
}

func pauseOperation(resume func() error) Operation {
	return pauseAction{resume: resume}
}
