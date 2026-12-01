package evals_test

import (
	"strings"
	"testing"

	"github.com/algolia/cli/pkg/cmd/agentstudio"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExperimentalMetricsCommandRegistration(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/evals/metrics"), httpmock.StringResponse(`{"metrics":[]}`))
	f, out := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "http://localhost:8000"
	root := agentstudio.NewAgentStudioCmd(f)
	cmd, _, err := root.Find([]string{"evals", "metrics", "list"})
	require.NoError(t, err)
	assert.Equal(t, "settings", cmd.Annotations["acls"])
	assert.Contains(t, strings.ToLower(cmd.Long), "experimental")
	_, err = test.Execute(root, "--base-url http://localhost:8000 evals metrics list", out)
	require.NoError(t, err)
	assert.JSONEq(t, `{"metrics":[]}`, strings.TrimSpace(out.String()))
	r.Verify(t)
}
