package factory

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type captureRequester struct{ url string }

func (c *captureRequester) Request(req *http.Request, _, _ time.Duration) (*http.Response, error) {
	c.url = req.URL.String()
	return &http.Response{StatusCode: 200, Header: make(http.Header)}, nil
}

func TestAgentStudioRouting(t *testing.T) {
	for _, tc := range []struct{ base, input, want string }{
		{"http://localhost:8000", "https://example.test/agent-studio/1/agents?limit=5", "http://localhost:8000/1/agents?limit=5"},
		{"https://review.example/agent-studio", "https://example.test/agent-studio/1/providers", "https://review.example/agent-studio/1/providers"},
		{"https://review.example/prefix", "https://example.test/agent-studio/1/agents/a/conversations", "https://review.example/prefix/1/agents/a/conversations"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			target, err := cmdutil.ParseAgentStudioURL(tc.base)
			require.NoError(t, err)
			capture := &captureRequester{}
			requester := agentStudioRequester{target: target, next: capture}
			req, err := http.NewRequest(http.MethodGet, tc.input, nil)
			require.NoError(t, err)
			_, err = requester.Request(req, 0, 0)
			require.NoError(t, err)
			assert.Equal(t, tc.want, capture.url)
		})
	}
}

func TestAgentStudioRoutingPreservesEncodedPath(t *testing.T) {
	target, err := cmdutil.ParseAgentStudioURL("https://review.example/prefix")
	require.NoError(t, err)
	capture := &captureRequester{}
	req, err := http.NewRequest(http.MethodGet, "https://example.test/agent-studio/1/agents/a%2Fb", nil)
	require.NoError(t, err)
	_, err = agentStudioRequester{target: target, next: capture}.Request(req, 0, 0)
	require.NoError(t, err)
	assert.Equal(t, "https://review.example/prefix/1/agents/a%2Fb", capture.url)
}

type failingRequester struct{ err error }

func (f failingRequester) Request(*http.Request, time.Duration, time.Duration) (*http.Response, error) {
	return nil, f.err
}

func TestAgentStudioRequesterKeepsErrorChainAndRedacts(t *testing.T) {
	target, err := cmdutil.ParseAgentStudioURL("https://review.example")
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/agent-studio/1/agents", nil)
	require.NoError(t, err)
	_, err = agentStudioRequester{target: target, apiKey: "secret-key", next: failingRequester{
		err: fmt.Errorf("dial secret-key: %w", context.DeadlineExceeded),
	}}.Request(req, 0, 0)
	require.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	assert.NotContains(t, err.Error(), "secret-key")
}

func TestAgentStudioRoutingRejectsInvalidURL(t *testing.T) {
	for _, input := range []string{"not-a-url", "ftp://example.com", "http://example.com?key=secret", "https://user:secret@example.com", "https://example.com/#secret", "http://remote.example"} {
		t.Run(input, func(t *testing.T) {
			_, err := cmdutil.ParseAgentStudioURL(input)
			require.Error(t, err)
			assert.NotContains(t, err.Error(), "secret")
		})
	}
}

func TestAgentStudioClientRoutesSDKRequests(t *testing.T) {
	paths := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		assert.Equal(t, "test-key", r.Header.Get("X-Algolia-API-Key"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{ "data": [], "pagination": {"page": 1, "limit": 20, "totalCount": 0, "totalPages": 0} }`)
	}))
	defer server.Close()
	cfg := &config.Config{}
	cfg.CurrentProfile.ApplicationID = "TESTAPP"
	cfg.CurrentProfile.APIKey = "test-key"
	f := New("test", cfg)
	f.AgentStudioBaseURL = server.URL
	client, err := f.AgentStudioClient()
	require.NoError(t, err)
	_, err = client.ListAgents(client.NewApiListAgentsRequest())
	require.NoError(t, err)
	_, err = client.ListProviders(client.NewApiListProvidersRequest())
	require.NoError(t, err)
	_, err = client.ListAgentConversations(client.NewApiListAgentConversationsRequest("agent-id"))
	require.NoError(t, err)
	assert.Equal(t, []string{"/1/agents", "/1/providers", "/1/agents/agent-id/conversations"}, paths)
}

func TestAgentStudioRequesterRejectsRedirects(t *testing.T) {
	redirected := false
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { redirected = true }))
	defer destination.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, destination.URL, http.StatusFound) }))
	defer server.Close()
	target, err := cmdutil.ParseAgentStudioURL(server.URL)
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/agent-studio/1/agents", nil)
	require.NoError(t, err)
	req.Header.Set("X-Algolia-API-Key", "test-key")
	res, err := newAgentStudioRequester(target, "test-key").Request(req, 0, 0)
	require.NoError(t, err)
	defer res.Body.Close()
	assert.Equal(t, http.StatusFound, res.StatusCode)
	assert.False(t, redirected)
}

func TestAgentStudioDefaultRoutingUnchanged(t *testing.T) {
	cfg := &config.Config{}
	cfg.CurrentProfile.ApplicationID = "TESTAPP"
	cfg.CurrentProfile.APIKey = "test-key"
	cfg.CurrentProfile.SearchHosts = []string{"https://search-override.example"}
	f := New("test", cfg)
	client, err := f.AgentStudioClient()
	require.NoError(t, err)
	assert.Nil(t, client.GetConfiguration().Requester)
	assert.Len(t, client.GetConfiguration().Hosts, 5)
}

func TestAgentStudioURLValidationErrorDoesNotLeakCredentials(t *testing.T) {
	cfg := &config.Config{}
	cfg.CurrentProfile.ApplicationID = "TESTAPP"
	cfg.CurrentProfile.APIKey = "api-secret"
	f := New("test", cfg)
	f.AgentStudioBaseURL = "https://username:url-secret@example.com"
	_, err := f.AgentStudioClient()
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "url-secret")
	assert.NotContains(t, err.Error(), "api-secret")
}

func TestAgentStudioClientPropagatesDeniedResponseWithoutKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"message":"missing required ACL"}`)
	}))
	defer server.Close()
	cfg := &config.Config{}
	cfg.CurrentProfile.ApplicationID = "TESTAPP"
	cfg.CurrentProfile.APIKey = "api-secret"
	f := New("test", cfg)
	f.AgentStudioBaseURL = server.URL
	client, err := f.AgentStudioClient()
	require.NoError(t, err)
	_, err = client.ListAgents(client.NewApiListAgentsRequest())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing required ACL")
	assert.NotContains(t, err.Error(), "api-secret")
}

func TestAgentStudioClientRedactsAPIKeyFromErrorResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"message":"invalid key api-secret"}`)
	}))
	defer server.Close()
	cfg := &config.Config{}
	cfg.CurrentProfile.ApplicationID = "TESTAPP"
	cfg.CurrentProfile.APIKey = "api-secret"
	f := New("test", cfg)
	f.AgentStudioBaseURL = server.URL
	client, err := f.AgentStudioClient()
	require.NoError(t, err)
	_, err = client.ListAgents(client.NewApiListAgentsRequest())
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "api-secret")
}
