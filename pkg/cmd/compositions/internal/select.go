package internal

import (
	"errors"
	"strings"

	"github.com/algolia/algoliasearch-client-go/v4/algolia/composition"
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/interactive"
)

// ResolveBodyMode validates --file and --interactive, defaulting to interactive
// when neither flag is passed on a terminal.
func ResolveBodyMode(cmd *cobra.Command, file string, interactive bool, canPrompt bool) (bool, error) {
	if interactive && file != "" {
		return false, cmdutil.FlagErrorf("exactly one of `--file` or `--interactive` is required")
	}
	if !interactive && file == "" {
		if canPrompt && !cmd.Flags().Changed("interactive") && !cmd.Flags().Changed("file") {
			return true, nil
		}
		return false, cmdutil.FlagErrorf("exactly one of `--file` or `--interactive` is required")
	}
	if interactive && !canPrompt {
		return false, cmdutil.FlagErrorf("`--interactive` requires a terminal; use `--file` instead")
	}
	return interactive, nil
}

// ResolveCompositionID returns the id from args, or prompts a selector over
// existing compositions when the argument is omitted on a terminal.
func ResolveCompositionID(
	args []string,
	canPrompt bool,
	prompter interactive.Prompter,
	clientF func() (*composition.APIClient, error),
) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	if !canPrompt {
		return "", cmdutil.FlagErrorf("a <composition-id> argument is required")
	}
	return SelectCompositionID(prompter, clientF)
}

// ResolveCompositionAndRuleID resolves a composition id and a rule id from args,
// prompting selectors for whichever is omitted on a terminal. The rule list is
// scoped to the resolved composition.
func ResolveCompositionAndRuleID(
	args []string,
	canPrompt bool,
	prompter interactive.Prompter,
	clientF func() (*composition.APIClient, error),
) (string, string, error) {
	compositionID, err := ResolveCompositionID(args, canPrompt, prompter, clientF)
	if err != nil {
		return "", "", err
	}
	if len(args) >= 2 {
		return compositionID, args[1], nil
	}
	if !canPrompt {
		return "", "", cmdutil.FlagErrorf("a <rule-id> argument is required")
	}
	ruleID, err := SelectRuleID(prompter, clientF, compositionID)
	if err != nil {
		return "", "", err
	}
	return compositionID, ruleID, nil
}

// ResolveOrPromptCompositionID returns the id from args, or prompts for an id
// with existing composition ids suggested on Tab when omitted on a terminal.
func ResolveOrPromptCompositionID(
	args []string,
	canPrompt bool,
	prompter interactive.Prompter,
	clientF func() (*composition.APIClient, error),
) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	if !canPrompt {
		return "", cmdutil.FlagErrorf("a <composition-id> argument is required")
	}
	ids, _ := listCompositionIDs(clientF)
	return promptID(prompter, "Composition ID", ids)
}

// ResolveOrPromptCompositionAndRuleID resolves the composition id and rule id
// from args, prompting for whichever is omitted with existing ids suggested on
// Tab.
func ResolveOrPromptCompositionAndRuleID(
	args []string,
	canPrompt bool,
	prompter interactive.Prompter,
	clientF func() (*composition.APIClient, error),
) (string, string, error) {
	compositionID, err := ResolveOrPromptCompositionID(args, canPrompt, prompter, clientF)
	if err != nil {
		return "", "", err
	}
	if len(args) >= 2 {
		return compositionID, args[1], nil
	}
	if !canPrompt {
		return "", "", cmdutil.FlagErrorf("a <rule-id> argument is required")
	}
	ids, _ := listRuleIDs(clientF, compositionID)
	ruleID, err := promptID(prompter, "Rule ID", ids)
	if err != nil {
		return "", "", err
	}
	return compositionID, ruleID, nil
}

// SelectRuleID lists the rules of a composition and prompts the user to pick one.
func SelectRuleID(prompter interactive.Prompter, clientF func() (*composition.APIClient, error), compositionID string) (string, error) {
	ids, err := listRuleIDs(clientF, compositionID)
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "", errors.New("no rules found for composition " + compositionID)
	}
	return prompter.Select("Rule", ids)
}

// SelectCompositionID lists existing compositions and prompts the user to pick
// one, returning its object id. Used when a command is called without the
// composition-id argument on a terminal.
func SelectCompositionID(prompter interactive.Prompter, clientF func() (*composition.APIClient, error)) (string, error) {
	ids, err := listCompositionIDs(clientF)
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "", errors.New("no compositions found")
	}
	return prompter.Select("Composition", ids)
}

func listCompositionIDs(clientF func() (*composition.APIClient, error)) ([]string, error) {
	client, err := clientF()
	if err != nil {
		return nil, err
	}
	res, err := client.ListCompositions(client.NewApiListCompositionsRequest())
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(res.Items))
	for i, comp := range res.Items {
		ids[i] = comp.ObjectID
	}
	return ids, nil
}

func listRuleIDs(clientF func() (*composition.APIClient, error), compositionID string) ([]string, error) {
	client, err := clientF()
	if err != nil {
		return nil, err
	}
	res, err := client.SearchCompositionRules(client.NewApiSearchCompositionRulesRequest(compositionID))
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(res.Hits))
	for i, hit := range res.Hits {
		ids[i] = hit.ObjectID
	}
	return ids, nil
}

func promptID(prompter interactive.Prompter, label string, existing []string) (string, error) {
	var opts []interactive.PromptOption
	if len(existing) > 0 {
		opts = append(opts, interactive.WithSuggest(func(toComplete string) []string {
			prefix := strings.ToLower(toComplete)
			var out []string
			for _, id := range existing {
				if strings.HasPrefix(strings.ToLower(id), prefix) {
					out = append(out, id)
				}
			}
			return out
		}))
	}
	return prompter.Input(label, func(val string) error {
		if strings.TrimSpace(val) == "" {
			return errors.New(label + " is required")
		}
		return nil
	}, opts...)
}
