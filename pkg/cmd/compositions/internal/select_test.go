package internal_test

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	compinternal "github.com/algolia/cli/pkg/cmd/compositions/internal"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/pkg/interactive"
)

func TestResolveBodyMode(t *testing.T) {
	newCmd := func(changed ...string) *cobra.Command {
		cmd := &cobra.Command{}
		cmd.Flags().String("file", "", "")
		cmd.Flags().Bool("interactive", false, "")
		for _, f := range changed {
			_ = cmd.Flags().Set(f, "true")
		}
		return cmd
	}

	got, err := compinternal.ResolveBodyMode(newCmd(), "", false, true)
	require.NoError(t, err)
	assert.True(t, got)

	_, err = compinternal.ResolveBodyMode(newCmd(), "", false, false)
	require.Error(t, err)

	_, err = compinternal.ResolveBodyMode(newCmd("file", "interactive"), "a.json", true, true)
	require.Error(t, err)

	_, err = compinternal.ResolveBodyMode(newCmd("interactive"), "", true, false)
	require.ErrorContains(t, err, "requires a terminal")
}

func TestResolveCompositionIDs(t *testing.T) {
	id, err := compinternal.ResolveCompositionID([]string{"c1"}, false, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "c1", id)

	_, err = compinternal.ResolveCompositionID(nil, false, nil, nil)
	require.ErrorContains(t, err, "<composition-id>")

	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "1/compositions"),
		httpmock.StringResponse(`{"items":[{"objectID":"alpha"},{"objectID":"beta"}],"nbPages":1}`))
	p := &interactive.ScriptedPrompter{Selects: map[string]string{"Composition": "beta"}}
	id, err = compinternal.ResolveCompositionID(nil, true, p, compositionClientFor(r))
	require.NoError(t, err)
	assert.Equal(t, "beta", id)
}

func TestResolveOrPromptIDs(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "1/compositions"),
		httpmock.StringResponse(`{"items":[{"objectID":"alpha"},{"objectID":"beta"}],"nbPages":1}`))
	r.Register(httpmock.REST("POST", "1/compositions/gamma/rules/search"),
		httpmock.StringResponse(`{"hits":[{"objectID":"rule-a"},{"objectID":"rule-b"}],"nbHits":2}`))

	p := &interactive.ScriptedPrompter{
		Inputs:   map[string]string{"Composition ID": "gamma", "Rule ID": "rule-new"},
		Recorded: map[string]interactive.PromptConfig{},
	}
	compID, ruleID, err := compinternal.ResolveOrPromptCompositionAndRuleID(nil, true, p, compositionClientFor(r))
	require.NoError(t, err)
	assert.Equal(t, "gamma", compID)
	assert.Equal(t, "rule-new", ruleID)
	assert.Equal(t, []string{"beta"}, p.Recorded["Composition ID"].Suggest("be"))
	assert.Equal(t, []string{"rule-b"}, p.Recorded["Rule ID"].Suggest("rule-b"))

	// List failure still allows typing a new composition ID.
	rErr := &httpmock.Registry{}
	rErr.Register(httpmock.REST("GET", "1/compositions"), httpmock.ErrorResponse())
	pErr := &interactive.ScriptedPrompter{
		Inputs:   map[string]string{"Composition ID": "new-comp"},
		Recorded: map[string]interactive.PromptConfig{},
	}
	id, err := compinternal.ResolveOrPromptCompositionID(nil, true, pErr, compositionClientFor(rErr))
	require.NoError(t, err)
	assert.Equal(t, "new-comp", id)
	assert.Nil(t, pErr.Recorded["Composition ID"].Suggest)
}
