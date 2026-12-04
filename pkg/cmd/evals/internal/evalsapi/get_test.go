package evalsapi_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/algolia/cli/pkg/cmd/evals/internal/evalsapi"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetUsesStringDetailFromErrorBody(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/evals/datasets"), func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: 422,
			Request:    req,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"detail":"not authorized for evaluations"}`)),
		}, nil
	})
	f, _ := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "http://localhost:8000"
	_, err := evalsapi.Get(f, "1/evals/datasets", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not authorized for evaluations")
}

func TestGetPreservesQueryValues(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "agent-studio/1/evals/datasets"), httpmock.StringResponse(`{"data":[]}`))
	f, _ := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "http://localhost:8000"
	_, err := evalsapi.Get(f, "1/evals/datasets", map[string]any{"page": 0, "hasFlags": false, "metricSlug": "a & b+c%"})
	require.NoError(t, err)
	r.Verify(t)
	require.Len(t, r.Requests, 1)
	q := r.Requests[0].URL.Query()
	assert.Equal(t, "0", q.Get("page"))
	assert.Equal(t, "false", q.Get("hasFlags"))
	assert.Equal(t, "a & b+c%", q.Get("metricSlug"))
	assert.Len(t, q, 3)
}
