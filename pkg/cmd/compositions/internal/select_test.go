package internal_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	compinternal "github.com/algolia/cli/pkg/cmd/compositions/internal"
	"github.com/algolia/cli/pkg/httpmock"
	"github.com/algolia/cli/pkg/interactive"
)

func TestResolveCompositionID_FromArg(t *testing.T) {
	// an explicit arg is returned as-is, no client or prompt needed.
	id, err := compinternal.ResolveCompositionID([]string{"c1"}, true, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "c1", id)
}

func TestResolveCompositionID_NoArgNoTTY(t *testing.T) {
	_, err := compinternal.ResolveCompositionID(nil, false, nil, nil)
	assert.Error(t, err)
}

func TestResolveCompositionID_Selector(t *testing.T) {
	r := &httpmock.Registry{}
	r.Register(httpmock.REST("GET", "1/compositions"),
		httpmock.StringResponse(`{"items":[{"objectID":"alpha"},{"objectID":"beta"}],"nbPages":1}`))

	prompter := &interactive.ScriptedPrompter{Selects: map[string]string{"Composition": "beta"}}

	id, err := compinternal.ResolveCompositionID(nil, true, prompter, compositionClientFor(r))
	require.NoError(t, err)
	assert.Equal(t, "beta", id)
}

type capturingPrompter struct {
	interactive.ScriptedPrompter
	lastSuggest func(string) []string
}

func (p *capturingPrompter) Input(label string, validate func(string) error, opts ...interactive.PromptOption) (string, error) {
	cfg := interactive.ApplyPromptOptions(opts)
	p.lastSuggest = cfg.Suggest
	return p.ScriptedPrompter.Input(label, validate, opts...)
}

func TestResolveOrPromptCompositionID(t *testing.T) {
	t.Run("from-arg", func(t *testing.T) {
		id, err := compinternal.ResolveOrPromptCompositionID([]string{"c1"}, false, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, "c1", id)
	})

	t.Run("no-arg-no-tty", func(t *testing.T) {
		_, err := compinternal.ResolveOrPromptCompositionID(nil, false, nil, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "a <composition-id> argument is required")
	})

	t.Run("prompts-with-suggestions-and-allows-new-id", func(t *testing.T) {
		r := &httpmock.Registry{}
		r.Register(httpmock.REST("GET", "1/compositions"),
			httpmock.StringResponse(`{"items":[{"objectID":"alpha"},{"objectID":"beta"}],"nbPages":1}`))

		prompter := &capturingPrompter{
			ScriptedPrompter: interactive.ScriptedPrompter{
				Inputs: map[string]string{"Composition ID": "gamma"},
			},
		}

		id, err := compinternal.ResolveOrPromptCompositionID(nil, true, prompter, compositionClientFor(r))
		require.NoError(t, err)
		assert.Equal(t, "gamma", id)
		require.NotNil(t, prompter.lastSuggest)
		assert.Equal(t, []string{"alpha", "beta"}, prompter.lastSuggest(""))
		assert.Equal(t, []string{"beta"}, prompter.lastSuggest("be"))
	})

	t.Run("allows-new-id-when-list-fails", func(t *testing.T) {
		r := &httpmock.Registry{}
		r.Register(httpmock.REST("GET", "1/compositions"), httpmock.ErrorResponse())

		prompter := &capturingPrompter{
			ScriptedPrompter: interactive.ScriptedPrompter{
				Inputs: map[string]string{"Composition ID": "new-comp"},
			},
		}

		id, err := compinternal.ResolveOrPromptCompositionID(nil, true, prompter, compositionClientFor(r))
		require.NoError(t, err)
		assert.Equal(t, "new-comp", id)
		assert.Nil(t, prompter.lastSuggest)
	})
}

func TestResolveOrPromptCompositionAndRuleID(t *testing.T) {
	t.Run("prompts-rule-id-with-suggestions", func(t *testing.T) {
		r := &httpmock.Registry{}
		r.Register(httpmock.REST("POST", "1/compositions/alpha/rules/search"),
			httpmock.StringResponse(`{"hits":[{"objectID":"rule-a"},{"objectID":"rule-b"}],"nbHits":2}`))

		prompter := &capturingPrompter{
			ScriptedPrompter: interactive.ScriptedPrompter{
				Inputs: map[string]string{"Rule ID": "rule-new"},
			},
		}

		compID, ruleID, err := compinternal.ResolveOrPromptCompositionAndRuleID([]string{"alpha"}, true, prompter, compositionClientFor(r))
		require.NoError(t, err)
		assert.Equal(t, "alpha", compID)
		assert.Equal(t, "rule-new", ruleID)
		require.NotNil(t, prompter.lastSuggest)
		assert.Equal(t, []string{"rule-a", "rule-b"}, prompter.lastSuggest(""))
		assert.Equal(t, []string{"rule-b"}, prompter.lastSuggest("rule-b"))
	})

	t.Run("prompts-both-ids-when-omitted-and-allows-typed-composition-id", func(t *testing.T) {
		r := &httpmock.Registry{}
		r.Register(httpmock.REST("GET", "1/compositions"),
			httpmock.StringResponse(`{"items":[{"objectID":"alpha"}],"nbPages":1}`))
		r.Register(httpmock.REST("POST", "1/compositions/custom-comp/rules/search"),
			httpmock.ErrorResponse())

		prompter := &capturingPrompter{
			ScriptedPrompter: interactive.ScriptedPrompter{
				Inputs: map[string]string{
					"Composition ID": "custom-comp",
					"Rule ID":        "rule-1",
				},
			},
		}

		compID, ruleID, err := compinternal.ResolveOrPromptCompositionAndRuleID(nil, true, prompter, compositionClientFor(r))
		require.NoError(t, err)
		assert.Equal(t, "custom-comp", compID)
		assert.Equal(t, "rule-1", ruleID)
	})
}
