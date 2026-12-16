package list_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/cmd/alloweddomains/list"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
)

const (
	agentID = "11111111-1111-4111-8111-111111111111"
	path    = "agent-studio/1/agents/" + agentID + "/allowed-domains"
	body    = `{"domains":[{"id":"22222222-2222-4222-8222-222222222222","appId":"TESTAPP","agentId":"11111111-1111-4111-8111-111111111111","domain":"https://example.com","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}]}`
)

func TestListAllowedDomains(t *testing.T) {
	for _, response := range []string{body, `{"domains":[]}`} {
		t.Run(response, func(t *testing.T) {
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("GET", path), httpmock.StringResponse(response))
			f, out := test.NewFactory(false, r, nil, "")
			cmd := list.NewListCmd(f)
			assert.Equal(t, "editSettings", cmd.Annotations["acls"])
			_, err := test.Execute(cmd, agentID, out)
			require.NoError(t, err)
			assert.JSONEq(t, response, strings.TrimSpace(out.String()))
			r.Verify(t)
		})
	}
}

func TestListAllowedDomainsErrors(t *testing.T) {
	t.Run("missing id", func(t *testing.T) {
		r := &httpmock.Registry{}
		f, out := test.NewFactory(false, r, nil, "")
		_, err := test.Execute(list.NewListCmd(f), "", out)
		require.Error(t, err)
		assert.Empty(t, r.Requests)
	})
	t.Run("API error", func(t *testing.T) {
		r := &httpmock.Registry{}
		r.Register(httpmock.REST("GET", path), func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusForbidden, Request: req, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"message":"access denied"}`))}, nil
		})
		f, out := test.NewFactory(false, r, nil, "")
		_, err := test.Execute(list.NewListCmd(f), agentID, out)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "access denied")
		assert.Empty(t, strings.TrimSpace(out.String()))
		r.Verify(t)
	})
}
