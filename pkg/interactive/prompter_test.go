package interactive

import (
	"testing"

	"github.com/AlecAivazis/survey/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/algolia/cli/pkg/iostreams"
	"github.com/algolia/cli/pkg/prompt"
)

func TestSurveyPrompter_UsesPromptVars(t *testing.T) {
	io, _, _, _ := iostreams.Test()
	p := NewSurveyPrompter(io)

	origAskOne := prompt.SurveyAskOne
	t.Cleanup(func() {
		prompt.SurveyAskOne = origAskOne
	})

	prompt.SurveyAskOne = func(sp survey.Prompt, response interface{}, _ ...survey.AskOpt) error {
		switch sp.(type) {
		case *survey.Input:
			*(response.(*string)) = "typed"
		case *survey.Confirm:
			*(response.(*bool)) = true
		case *survey.Select:
			*(response.(*string)) = "picked"
		case *survey.MultiSelect:
			*(response.(*[]int)) = []int{1}
		}
		return nil
	}

	in, err := p.Input("x", nil)
	require.NoError(t, err)
	assert.Equal(t, "typed", in)

	c, err := p.Confirm("x")
	require.NoError(t, err)
	assert.True(t, c)

	sel, err := p.Select("x", []string{"a", "b"})
	require.NoError(t, err)
	assert.Equal(t, "picked", sel)

	multi, err := p.MultiSelect("x", []string{"a", "b"})
	require.NoError(t, err)
	assert.Equal(t, []int{1}, multi)
}

func TestSurveyPrompter_HelpAndSelectDefault(t *testing.T) {
	io, _, out, _ := iostreams.Test()
	orig := prompt.SurveyAskOne
	t.Cleanup(func() { prompt.SurveyAskOne = orig })

	var last survey.Prompt
	prompt.SurveyAskOne = func(sp survey.Prompt, _ interface{}, _ ...survey.AskOpt) error {
		last = sp
		return nil
	}

	p := NewSurveyPrompter(io)
	_, _ = p.Input("x", nil, WithHelp("input help"))
	_, _ = p.Confirm("x", WithHelp("confirm help"))
	_, _ = p.Select("x", []string{"a", "b"}, WithHelp("select help"), WithDefault("b"))
	assert.Equal(t, "b", last.(*survey.Select).Default)
	_, _ = p.Select("x", []string{"a", "b"}, WithDefault("z"))
	assert.Nil(t, last.(*survey.Select).Default)
	_, _ = p.MultiSelect("x", []string{"a"}, WithHelp("multi help"))

	for _, want := range []string{"input help", "confirm help", "select help", "multi help"} {
		assert.Contains(t, out.String(), want)
	}
}
