package get_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/cmd/alloweddomains/get"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
)

const agentID = "11111111-1111-4111-8111-111111111111"
const domainID = "22222222-2222-4222-8222-222222222222"
const path = "agent-studio/1/agents/" + agentID + "/allowed-domains/" + domainID
const body = `{"id":"22222222-2222-4222-8222-222222222222","appId":"TESTAPP","agentId":"11111111-1111-4111-8111-111111111111","domain":"https://example.com","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}`

func TestGetAllowedDomain(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", path), httpmock.StringResponse(body))
	f, out := test.NewFactory(false, r, nil, "")
	cmd := get.NewGetCmd(f)
	assert.Equal(t, "editSettings", cmd.Annotations["acls"])
	_, err := test.Execute(cmd, agentID+" "+domainID, out)
	require.NoError(t, err)
	assert.JSONEq(t, body, strings.TrimSpace(out.String()))
	r.Verify(t)
}

func TestGetAllowedDomainErrors(t *testing.T) {
	t.Run("missing id", func(t *testing.T) {
		r := &httpmock.Registry{}
		f, out := test.NewFactory(false, r, nil, "")
		_, err := test.Execute(get.NewGetCmd(f), agentID, out)
		require.Error(t, err)
		assert.Empty(t, r.Requests)
	})
	t.Run("API error", func(t *testing.T) {
		r := &httpmock.Registry{}
		r.Register(httpmock.REST("GET", path), func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusNotFound, Request: req, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"message":"allowed domain not found"}`))}, nil
		})
		f, out := test.NewFactory(false, r, nil, "")
		_, err := test.Execute(get.NewGetCmd(f), agentID+" "+domainID, out)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "allowed domain not found")
		assert.Empty(t, strings.TrimSpace(out.String()))
		r.Verify(t)
	})
}
