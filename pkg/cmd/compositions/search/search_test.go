package search_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	compsearch "github.com/algolia/cli/pkg/cmd/compositions/search"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/pkg/interactive"
	"github.com/algolia/cli/test"
)

func TestSearchComposition(t *testing.T) {
	tests := []struct {
		name    string
		cli     string
		mock    string
		wantOut string
	}{
		{
			name:    "basic query returns hits",
			cli:     "my-comp shirt",
			mock:    `{"hits":[{"objectID":"obj1","name":"shirt"}],"nbHits":1,"page":0,"hitsPerPage":20,"processingTimeMS":5}`,
			wantOut: `{"hits":[{"name":"shirt","objectID":"obj1"}],"hitsPerPage":20,"nbHits":1,"page":0,"processingTimeMS":5,"results":null}`,
		},
		{
			name:    "no results",
			cli:     "my-comp nomatch",
			mock:    `{"hits":[],"nbHits":0}`,
			wantOut: `{"hits":[],"nbHits":0,"results":null}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &httpmock.Registry{}
			r.Register(
				httpmock.REST("POST", "1/compositions/my-comp/run"),
				httpmock.StringResponse(tt.mock),
			)

			f, out := test.NewFactory(false, r, nil, "")
			cmd := compsearch.NewSearchCmd(f)
			_, err := test.Execute(cmd, tt.cli, out)
			require.NoError(t, err)

			assert.JSONEq(t, tt.wantOut, strings.TrimSpace(out.String()))
			r.Verify(t)
		})
	}
}

func TestSearchComposition_MissingQuery(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := compsearch.NewSearchCmd(f)
	_, err := test.Execute(cmd, "my-comp", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "a <query> argument is required")
}

func TestSearchComposition_Interactive(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(
		httpmock.REST("POST", "1/compositions/my-comp/run"),
		httpmock.StringResponse(`{"hits":[],"nbHits":0}`),
	)

	f, out := test.NewFactory(true, r, nil, "")
	// Empty script: decline the optional params, producing an empty request body.
	f.Prompter = &interactive.ScriptedPrompter{}

	cmd := compsearch.NewSearchCmd(f)
	_, err := test.Execute(cmd, "my-comp --interactive", out)
	require.NoError(t, err)

	assert.JSONEq(t, `{"hits":[],"nbHits":0,"results":null}`, strings.TrimSpace(out.String()))
	r.Verify(t)
}

func TestSearchComposition_DefaultsToInteractiveOnTTY(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(
		httpmock.REST("GET", "1/compositions"),
		httpmock.StringResponse(`{"items":[{"objectID":"my-comp"}],"nbPages":1}`),
	)
	r.Register(
		httpmock.REST("POST", "1/compositions/my-comp/run"),
		httpmock.StringResponse(`{"hits":[],"nbHits":0}`),
	)

	f, out := test.NewFactory(true, r, nil, "")
	f.Prompter = &interactive.ScriptedPrompter{
		Selects: map[string]string{"Composition": "my-comp"},
	}

	cmd := compsearch.NewSearchCmd(f)
	_, err := test.Execute(cmd, "", out)
	require.NoError(t, err)
	assert.JSONEq(t, `{"hits":[],"nbHits":0,"results":null}`, strings.TrimSpace(out.String()))
	r.Verify(t)
}

func TestSearchComposition_ExplicitInteractiveFalseOnTTY(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(true, r, nil, "")
	cmd := compsearch.NewSearchCmd(f)
	_, err := test.Execute(cmd, "my-comp --interactive=false", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "a <query> argument is required")
	assert.Empty(t, r.Requests)
}

func TestSearchComposition_InteractiveNoTTY(t *testing.T) {
	r := &httpmock.Registry{}
	f, out := test.NewFactory(false, r, nil, "")
	cmd := compsearch.NewSearchCmd(f)
	_, err := test.Execute(cmd, "my-comp --interactive", out)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "requires a terminal")
}

func TestSearchComposition_InteractiveRejectsQueryAndFlags(t *testing.T) {
	// --interactive builds the whole request; a positional query or the flags
	// would be silently ignored, so they are rejected.
	for _, cli := range []string{`my-comp "shirt" --interactive`, "my-comp --interactive --hits-per-page 5"} {
		r := &httpmock.Registry{}
		f, out := test.NewFactory(true, r, nil, "")
		cmd := compsearch.NewSearchCmd(f)
		_, err := test.Execute(cmd, cli, out)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "builds the whole request")
	}
}
