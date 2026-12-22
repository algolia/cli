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
func ResolveBodyMode(cmd *cobra.Command, file string, isInteractive, canPrompt bool) (bool, error) {
	if isInteractive && file != "" {
		return false, cmdutil.FlagErrorf("exactly one of `--file` or `--interactive` is required")
	}
	if !isInteractive && file == "" {
		if canPrompt && !cmd.Flags().Changed("interactive") && !cmd.Flags().Changed("file") {
			return true, nil
		}
		return false, cmdutil.FlagErrorf("exactly one of `--file` or `--interactive` is required")
	}
	if isInteractive && !canPrompt {
		return false, cmdutil.FlagErrorf("`--interactive` requires a terminal; use `--file` instead")
	}
	return isInteractive, nil
}

// ResolveCompositionID returns args[0] or prompts a selector over existing compositions.
func ResolveCompositionID(
	args []string,
	canPrompt bool,
	prompter interactive.Prompter,
	clientF func() (*composition.APIClient, error),
) (string, error) {
	return resolveArg(args, 0, "a <composition-id> argument is required", canPrompt, func() (string, error) {
		return SelectCompositionID(prompter, clientF)
	})
}

// ResolveCompositionAndRuleID resolves composition and rule IDs from args or selectors.
func ResolveCompositionAndRuleID(
	args []string,
	canPrompt bool,
	prompter interactive.Prompter,
	clientF func() (*composition.APIClient, error),
) (string, string, error) {
	compID, err := ResolveCompositionID(args, canPrompt, prompter, clientF)
	if err != nil {
		return "", "", err
	}
	ruleID, err := resolveArg(args, 1, "a <rule-id> argument is required", canPrompt, func() (string, error) {
		return SelectRuleID(prompter, clientF, compID)
	})
	return compID, ruleID, err
}

// ResolveOrPromptCompositionID returns args[0] or prompts for an ID with Tab suggestions.
func ResolveOrPromptCompositionID(
	args []string,
	canPrompt bool,
	prompter interactive.Prompter,
	clientF func() (*composition.APIClient, error),
) (string, error) {
	return resolveArg(args, 0, "a <composition-id> argument is required", canPrompt, func() (string, error) {
		ids, _ := listCompositionIDs(clientF)
		return promptID(prompter, "Composition ID", ids)
	})
}

// ResolveOrPromptCompositionAndRuleID resolves composition and rule IDs from args or Tab-suggested prompts.
func ResolveOrPromptCompositionAndRuleID(
	args []string,
	canPrompt bool,
	prompter interactive.Prompter,
	clientF func() (*composition.APIClient, error),
) (string, string, error) {
	compID, err := ResolveOrPromptCompositionID(args, canPrompt, prompter, clientF)
	if err != nil {
		return "", "", err
	}
	ruleID, err := resolveArg(args, 1, "a <rule-id> argument is required", canPrompt, func() (string, error) {
		ids, _ := listRuleIDs(clientF, compID)
		return promptID(prompter, "Rule ID", ids)
	})
	return compID, ruleID, err
}

// SelectCompositionID lists existing compositions and prompts the user to pick one.
func SelectCompositionID(prompter interactive.Prompter, clientF func() (*composition.APIClient, error)) (string, error) {
	return selectID(prompter, "Composition", "no compositions found", func() ([]string, error) {
		return listCompositionIDs(clientF)
	})
}

// SelectRuleID lists the rules of a composition and prompts the user to pick one.
func SelectRuleID(prompter interactive.Prompter, clientF func() (*composition.APIClient, error), compositionID string) (string, error) {
	return selectID(prompter, "Rule", "no rules found for composition "+compositionID, func() ([]string, error) {
		return listRuleIDs(clientF, compositionID)
	})
}

func resolveArg(args []string, idx int, missingMsg string, canPrompt bool, prompt func() (string, error)) (string, error) {
	if len(args) > idx {
		return args[idx], nil
	}
	if !canPrompt {
		return "", cmdutil.FlagErrorf("%s", missingMsg)
	}
	return prompt()
}

func selectID(prompter interactive.Prompter, label, emptyMsg string, list func() ([]string, error)) (string, error) {
	ids, err := list()
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		return "", errors.New(emptyMsg)
	}
	return prompter.Select(label, ids)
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
