package list_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/cmd/conversations/list"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/test"
)

const (
	agentID  = "11111111-1111-4111-8111-111111111111"
	listPath = "agent-studio/1/agents/" + agentID + "/conversations"
	listBody = `{
  "data": [
    {
      "id": "33333333-3333-4333-8333-333333333333",
      "agentId": "11111111-1111-4111-8111-111111111111",
      "createdAt": "2026-01-01T00:00:00Z",
      "updatedAt": "2026-01-01T00:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "totalCount": 1,
    "totalPages": 1
  }
}`
	emptyListBody = `{
  "data": [],
  "pagination": {
    "page": 1,
    "limit": 10,
    "totalCount": 0,
    "totalPages": 0
  }
}`
)

func TestListConversations(t *testing.T) {
	tests := []struct {
		name    string
		cli     string
		mock    string
		wantOut string
		wantQ   map[string]string
	}{
		{
			name:    "single conversation",
			cli:     agentID,
			mock:    listBody,
			wantOut: listBody,
		},
		{
			name:    "pagination and dates",
			cli:     agentID + " --page 2 --limit 20 --start-date 2026-01-01 --end-date 2026-01-31 --include-feedback",
			mock:    emptyListBody,
			wantOut: emptyListBody,
			wantQ: map[string]string{
				"page":            "2",
				"limit":           "20",
				"startDate":       "2026-01-01",
				"endDate":         "2026-01-31",
				"includeFeedback": "true",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("GET", listPath), httpmock.StringResponse(tt.mock))

			f, out := test.NewFactory(false, r, nil, "")
			cmd := list.NewListCmd(f)
			_, err := test.Execute(cmd, tt.cli, out)
			require.NoError(t, err)

			assert.JSONEq(t, tt.wantOut, strings.TrimSpace(out.String()))
			r.Verify(t)

			if tt.wantQ != nil {
				require.Len(t, r.Requests, 1)
				q := r.Requests[0].URL.Query()
				for k, v := range tt.wantQ {
					assert.Equal(t, v, q.Get(k), "query %s", k)
				}
			}
		})
	}
}

func TestListConversations_MissingArg(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := list.NewListCmd(f)
	_, err := test.Execute(cmd, "", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "agentstudio conversations list requires a <agent-id> argument")
}

func TestListConversations_ImpactAnalytics(t *testing.T) {
	const response = `{
  "data": [{
    "id": "33333333-3333-4333-8333-333333333333",
    "agentId": "11111111-1111-4111-8111-111111111111",
    "createdAt": "2026-01-01T00:00:00Z",
    "updatedAt": "2026-01-01T00:00:00Z",
    "impactAnalytics": {"hasView": true, "hasClick": false, "hasConversion": false, "hasAlgoliaSearch": true}
  }],
  "pagination": {"page": 1, "limit": 10, "totalCount": 1, "totalPages": 1},
  "analyticsDegraded": false
}`
	tests := []struct {
		name     string
		flags    string
		want     string
		present  bool
		degraded bool
	}{
		{name: "omitted"},
		{name: "enabled with filters", flags: " --include-impact-analytics --page 2 --limit 20 --start-date 2026-01-01 --include-feedback", want: "true", present: true},
		{name: "explicit false", flags: " --include-impact-analytics=false", want: "false", present: true},
		{name: "degraded analytics", flags: " --include-impact-analytics", want: "true", present: true, degraded: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := response
			if tt.degraded {
				body = strings.Replace(body, `{"hasView": true, "hasClick": false, "hasConversion": false, "hasAlgoliaSearch": true}`, `null`, 1)
				body = strings.Replace(body, `"analyticsDegraded": false`, `"analyticsDegraded": true`, 1)
			}
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("GET", listPath), httpmock.StringResponse(body))
			f, out := test.NewFactory(false, r, nil, "")
			_, err := test.Execute(list.NewListCmd(f), agentID+tt.flags, out)
			require.NoError(t, err)
			r.Verify(t)
			require.Len(t, r.Requests, 1)
			q := r.Requests[0].URL.Query()
			values, present := q["includeImpactAnalytics"]
			assert.Equal(t, tt.present, present)
			if tt.present {
				assert.Equal(t, []string{tt.want}, values)
			}
			if tt.name == "enabled with filters" {
				assert.Equal(t, "2", q.Get("page"))
				assert.Equal(t, "20", q.Get("limit"))
				assert.Equal(t, "2026-01-01", q.Get("startDate"))
				assert.Equal(t, "true", q.Get("includeFeedback"))
			}
			wantBody := body
			if tt.degraded {
				// The current SDK drops null impactAnalytics while preserving analyticsDegraded.
				wantBody = strings.Replace(wantBody, `,
    "impactAnalytics": null`, "", 1)
			}
			assert.JSONEq(t, wantBody, strings.TrimSpace(out.String()))
		})
	}
}

func TestListConversations_ImpactAnalyticsAPIError(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", listPath), httpmock.ErrorResponseWithBody(map[string]string{
		"message": "Impact analytics unavailable",
	}))
	f, out := test.NewFactory(false, r, nil, "")

	_, err := test.Execute(list.NewListCmd(f), agentID+" --include-impact-analytics", out)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "Impact analytics unavailable")
	assert.Empty(t, strings.TrimSpace(out.String()))
	r.Verify(t)
	require.Len(t, r.Requests, 1)
	assert.Equal(t, "true", r.Requests[0].URL.Query().Get("includeImpactAnalytics"))
}

func TestListConversations_Filters(t *testing.T) {
	tests := []struct {
		name   string
		flags  string
		want   map[string]string
		absent []string
	}{
		{name: "omitted", absent: []string{"feedbackVote", "clicked", "converted", "hasAlgoliaSearch"}},
		{name: "positive votes and impact", flags: " --include-feedback --feedback-vote 1 --include-impact-analytics --clicked --converted --has-algolia-search --page 2 --limit 20", want: map[string]string{"includeFeedback": "true", "feedbackVote": "1", "includeImpactAnalytics": "true", "clicked": "true", "converted": "true", "hasAlgoliaSearch": "true", "page": "2", "limit": "20"}},
		{name: "zero vote and false impact", flags: " --include-feedback --feedback-vote 0 --include-impact-analytics --clicked=false --converted=false --has-algolia-search=false", want: map[string]string{"feedbackVote": "0", "clicked": "false", "converted": "false", "hasAlgoliaSearch": "false"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			r.Register(httpmock.REST("GET", listPath), httpmock.StringResponse(emptyListBody))
			f, out := test.NewFactory(false, r, nil, "")
			_, err := test.Execute(list.NewListCmd(f), agentID+tt.flags, out)
			require.NoError(t, err)
			r.Verify(t)
			require.Len(t, r.Requests, 1)
			q := r.Requests[0].URL.Query()
			for key, value := range tt.want {
				assert.Equal(t, []string{value}, q[key], "query %s", key)
			}
			for _, key := range tt.absent {
				assert.False(t, q.Has(key), "unexpected query %s", key)
			}
			assert.JSONEq(t, emptyListBody, strings.TrimSpace(out.String()))
		})
	}
}

func TestListConversations_InvalidFilters(t *testing.T) {
	tests := []struct{ flags, message string }{
		{" --feedback-vote 1", "feedback-vote requires --include-feedback"},
		{" --include-feedback=false --feedback-vote 0", "feedback-vote requires --include-feedback"},
		{" --include-feedback --feedback-vote -1", "feedback-vote must be 0 or 1"},
		{" --include-feedback --feedback-vote 2", "feedback-vote must be 0 or 1"},
		{" --include-feedback --feedback-vote invalid", "invalid"},
		{" --clicked", "require --include-impact-analytics"},
		{" --converted=false", "require --include-impact-analytics"},
		{" --include-impact-analytics=false --has-algolia-search=false", "require --include-impact-analytics"},
		{" --include-impact-analytics --clicked=invalid", "invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.flags, func(t *testing.T) {
			r := &httpmock.Registry{}
			f, out := test.NewFactory(false, r, nil, "")
			_, err := test.Execute(list.NewListCmd(f), agentID+tt.flags, out)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.message)
			assert.Empty(t, r.Requests)
		})
	}
}
