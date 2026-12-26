package operations

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kyverno/chainsaw/pkg/apis/v1alpha1"
	enginecontext "github.com/kyverno/chainsaw/pkg/runner/context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/clock"
)

func TestPodLogsCheck(t *testing.T) {
	dir := t.TempDir()
	//nolint:gosec // The kubectl fixture must be executable.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "kubectl"), []byte("#!/bin/sh\nprintf 'pod/my-pod ready\\n'\n"), 0o700))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	tc := enginecontext.EmptyContext(clock.RealClock{}).WithTimeouts(v1alpha1.Timeouts{
		Exec: &metav1.Duration{Duration: 5 * time.Second},
	})
	for _, test := range []struct {
		name    string
		check   string
		wantErr bool
	}{
		{name: "without check"},
		{name: "matching logs", check: "ready"},
		{name: "missing text", check: "not-ready", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			logs := v1alpha1.PodLogs{
				ActionObjectSelector: v1alpha1.ActionObjectSelector{ObjectName: v1alpha1.ObjectName{
					Name:      "my-pod",
					Namespace: "default",
				}},
			}
			if test.check != "" {
				logs.Check = new(v1alpha1.NewCheck(map[string]any{
					"(contains($stdout, '" + test.check + "'))": true,
				}))
			}
			op := logsOperation(logs)
			_, err := op.Execute(context.Background(), tc)
			if test.wantErr {
				assert.ErrorContains(t, err, "contains($stdout, 'not-ready')")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
