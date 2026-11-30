package agentstudio_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/algolia/cli/pkg/auth"
	"github.com/algolia/cli/pkg/cmd/factory"
	"github.com/algolia/cli/pkg/cmd/root"
	"github.com/algolia/cli/pkg/config"
	"github.com/algolia/cli/pkg/iostreams"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandRoutesWithExplicitACLPreflight(t *testing.T) {
	var searchPaths, agentPaths []string
	search := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		searchPaths = append(searchPaths, r.URL.Path)
		assert.Equal(t, "test-key", r.Header.Get("X-Algolia-API-Key"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"keys":[]}`)
	}))
	defer search.Close()
	agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agentPaths = append(agentPaths, r.URL.Path)
		assert.Equal(t, "test-key", r.Header.Get("X-Algolia-API-Key"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[],"pagination":{"page":1,"limit":20,"totalCount":0,"totalPages":0}}`)
	}))
	defer agent.Close()
	cfg := &config.Config{}
	cfg.CurrentProfile.ApplicationID = "TESTAPP"
	cfg.CurrentProfile.APIKey = "test-key"
	f := factory.New("test", cfg)
	f.IOStreams, _, _, _ = iostreams.Test()
	cmd := root.NewRootCmd(f)
	cmd.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error { return auth.CheckACLs(cmd, f) }
	cmd.SetArgs([]string{"--application-id", "TESTAPP", "--api-key", "test-key", "agentstudio", "--base-url", agent.URL, "agents", "list", "--search-hosts", search.URL})
	_, err := cmd.ExecuteC()
	require.NoError(t, err)
	assert.Equal(t, []string{"/1/keys"}, searchPaths)
	assert.Equal(t, []string{"/1/agents"}, agentPaths)
}
