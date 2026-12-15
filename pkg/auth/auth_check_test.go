package auth

import (
	"os"
	"testing"
	"time"

	"github.com/algolia/algoliasearch-client-go/v4/algolia/search"
	"github.com/algolia/cli/api/dashboard"
	"github.com/algolia/cli/pkg/config"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
)

func TestRemediation(t *testing.T) {
	t.Run("signed out", func(t *testing.T) {
		keyring.MockInit()

		assert.Contains(
			t,
			Remediation(config.ErrApplicationIDNotConfigured),
			"algolia auth login",
		)
	})

	t.Run("signed in", func(t *testing.T) {
		keyring.MockInit()
		require.NoError(t, SaveToken(&dashboard.OAuthTokenResponse{
			AccessToken: "tok-1",
			ExpiresIn:   3600,
			CreatedAt:   time.Now().Unix(),
		}))

		assert.Contains(
			t,
			Remediation(config.ErrAPIKeyNotConfigured),
			"algolia application select",
		)
	})

	t.Run("api key missing from the keychain", func(t *testing.T) {
		keyring.MockInit()

		assert.Empty(t, Remediation(config.ErrAPIKeyMissingFromKeychain))
	})
}

func TestWithRemediation(t *testing.T) {
	keyring.MockInit()

	wrapped := WithRemediation(config.ErrAPIKeyNotConfigured)
	require.ErrorIs(t, wrapped, config.ErrAPIKeyNotConfigured)
	assert.Contains(t, wrapped.Error(), "algolia auth login")

	other := assert.AnError
	assert.Same(t, other, WithRemediation(other))
}

func Test_CheckACLs(t *testing.T) {
	// Remove these environment variables before the tests
	os.Unsetenv("ALGOLIA_APPLICATION_ID")
	os.Unsetenv("ALGOLIA_API_KEY")

	tests := []struct {
		name           string
		cmd            *cobra.Command
		adminKey       bool
		ACLs           []search.Acl
		wantErr        bool
		wantErrMessage string
	}{
		{
			name: "need no acls",
			cmd: &cobra.Command{
				Annotations: map[string]string{},
			},
			adminKey: false,
			ACLs:     []search.Acl{},
			wantErr:  false,
		},
		{
			name: "need admin key, not admin key",
			cmd: &cobra.Command{
				Annotations: map[string]string{
					"acls": "admin",
				},
			},
			adminKey:       false,
			ACLs:           []search.Acl{},
			wantErr:        true,
			wantErrMessage: "this command requires an admin API key. Use the `--api-key` flag with a valid admin API key",
		},
		{
			name: "need admin key, admin key",
			cmd: &cobra.Command{
				Annotations: map[string]string{
					"acls": "admin",
				},
			},
			adminKey:       true,
			ACLs:           []search.Acl{},
			wantErr:        false,
			wantErrMessage: "",
		},
		{
			name: "need ACLs, missing ACLs",
			cmd: &cobra.Command{
				Annotations: map[string]string{
					"acls": "search",
				},
			},
			adminKey: false,
			ACLs:     []search.Acl{},
			wantErr:  true,
			wantErrMessage: `Missing API key ACL(s): search
Edit your profile or use the ` + "`--api-key`" + ` flag to provide an API key with the missing ACLs.
See https://www.algolia.com/doc/guides/security/api-keys/#rights-and-restrictions for more information`,
		},
		{
			name: "need ACLs, has ACLs",
			cmd: &cobra.Command{
				Annotations: map[string]string{
					"acls": "search",
				},
			},
			adminKey: false,
			ACLs:     []search.Acl{search.ACL_SEARCH},
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httpmock.Registry{}
			if tt.adminKey {
				r.Register(
					httpmock.REST("GET", "1/keys"),
					httpmock.JSONResponse(search.ListApiKeysResponse{}),
				)
			} else {
				r.Register(
					httpmock.REST("GET", "1/keys"),
					httpmock.ErrorResponse(),
				)
			}

			if tt.ACLs != nil && !tt.adminKey {
				r.Register(
					httpmock.REST("GET", "1/keys/test"),
					httpmock.JSONResponse(search.ApiKey{Acl: tt.ACLs}),
				)
			}

			f, _ := test.NewFactory(false, &r, nil, "")
			f.Config.Profile().APIKey = "test"

			err := CheckACLs(tt.cmd, f)
			if tt.wantErr {
				assert.EqualError(t, err, tt.wantErrMessage)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAgentStudioOverrideRequiresExplicitValidSearchHosts(t *testing.T) {
	for _, tc := range []struct {
		name, flag string
		wantErr    bool
	}{
		{name: "missing", wantErr: true},
		{name: "empty", flag: "", wantErr: true},
		{name: "invalid", flag: "not a host", wantErr: true},
		{name: "credentials", flag: "https://user:secret@example.com", wantErr: true},
		{name: "path", flag: "https://example.com/path", wantErr: true},
		{name: "remote http", flag: "http://remote.example", wantErr: true},
		{name: "explicit https", flag: "https://search.example", wantErr: false},
		{name: "loopback http", flag: "http://127.0.0.1:8080", wantErr: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("GET", "1/keys"), httpmock.JSONResponse(search.ListApiKeysResponse{}))
			f, _ := test.NewFactory(false, r, nil, "")
			f.AgentStudioBaseURL = "http://localhost:8000"
			cmd := &cobra.Command{Annotations: map[string]string{"acls": "settings"}}
			cmd.Flags().StringSliceVar(&f.Config.Profile().SearchHosts, "search-hosts", nil, "")
			if tc.name != "missing" {
				require.NoError(t, cmd.Flags().Set("search-hosts", tc.flag))
			}
			err := CheckACLs(cmd, f)
			if tc.wantErr {
				require.Error(t, err)
				assert.NotContains(t, err.Error(), "secret")
				assert.Empty(t, r.Requests)
			} else {
				require.NoError(t, err)
				r.Verify(t)
			}
		})
	}
}

func TestAgentStudioInvalidBaseURLFailsBeforeACLRequest(t *testing.T) {
	r := &httpmock.Registry{}
	f, _ := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "https://user:url-secret@example.com"
	cmd := &cobra.Command{Annotations: map[string]string{"acls": "settings"}}
	cmd.Flags().StringSliceVar(&f.Config.Profile().SearchHosts, "search-hosts", nil, "")
	require.NoError(t, cmd.Flags().Set("search-hosts", "https://search.example"))
	err := CheckACLs(cmd, f)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "url-secret")
	assert.Empty(t, r.Requests)
}

func TestAgentStudioPreflightRedactsAPIKeyFromErrors(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "1/keys"), httpmock.ErrorResponse())
	r.Register(httpmock.REST("GET", "1/keys/api-secret"), httpmock.ErrorResponseWithBody(map[string]string{"message": "invalid api-secret"}))
	f, _ := test.NewFactory(false, r, nil, "")
	f.Config.Profile().APIKey = "api-secret"
	f.AgentStudioBaseURL = "http://localhost:8000"
	cmd := &cobra.Command{Annotations: map[string]string{"acls": "settings"}}
	cmd.Flags().StringSliceVar(&f.Config.Profile().SearchHosts, "search-hosts", nil, "")
	require.NoError(t, cmd.Flags().Set("search-hosts", "https://search.example"))
	err := CheckACLs(cmd, f)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "api-secret")
}

func TestRequiresBaseURLFailsBeforeACLRequest(t *testing.T) {
	r := &httpmock.Registry{}
	f, _ := test.NewFactory(false, r, nil, "")
	cmd := &cobra.Command{Annotations: map[string]string{"acls": "settings", "requires-base-url": "true"}}
	err := CheckACLs(cmd, f)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--base-url")
	assert.Empty(t, r.Requests)
}

func TestAgentStudioEmptyBaseURLDoesNotFallBack(t *testing.T) {
	r := &httpmock.Registry{}
	f, _ := test.NewFactory(false, r, nil, "")
	cmd := &cobra.Command{Annotations: map[string]string{"acls": "settings"}}
	cmd.Flags().StringVar(&f.AgentStudioBaseURL, "base-url", "", "")
	require.NoError(t, cmd.Flags().Set("base-url", ""))
	err := CheckACLs(cmd, f)
	require.Error(t, err)
	assert.Empty(t, r.Requests)
}

func TestAgentStudioOverrideRejectsConflictingSearchHostsEnvironment(t *testing.T) {
	t.Setenv("ALGOLIA_SEARCH_HOSTS", "https://unexpected.example")
	r := &httpmock.Registry{}
	f, _ := test.NewFactory(false, r, nil, "")
	f.AgentStudioBaseURL = "http://localhost:8000"
	cmd := &cobra.Command{Annotations: map[string]string{"acls": "settings"}}
	cmd.Flags().StringSliceVar(&f.Config.Profile().SearchHosts, "search-hosts", nil, "")
	require.NoError(t, cmd.Flags().Set("search-hosts", "https://explicit.example"))
	err := CheckACLs(cmd, f)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ALGOLIA_SEARCH_HOSTS")
	assert.Empty(t, r.Requests)
}
