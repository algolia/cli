package cmdutil

import (
	"fmt"

	"github.com/algolia/algoliasearch-client-go/v4/algolia/composition"
	"github.com/algolia/algoliasearch-client-go/v4/algolia/search"
	"github.com/algolia/cli/api/crawler"
	"github.com/spf13/cobra"
)

// IndexNames returns a function to list the index names from the given search client.
func IndexNames(
	clientF func() (*search.APIClient, error),
) func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		client, err := clientF()
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}
		res, err := client.ListIndices(client.NewApiListIndicesRequest())
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}

		names := make([]string, 0, len(res.Items))
		for _, index := range res.Items {
			names = append(names, index.Name)
		}
		return names, cobra.ShellCompDirectiveNoFileComp
	}
}

func completePositional(fetchers ...func(args []string) ([]string, error)) cobra.CompletionFunc {
	return func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) >= len(fetchers) {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		items, err := fetchers[len(args)](args)
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}
		return items, cobra.ShellCompDirectiveNoFileComp
	}
}

func compositionIDFetcher(clientF func() (*composition.APIClient, error)) func([]string) ([]string, error) {
	return func(_ []string) ([]string, error) {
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
}

func ruleIDFetcher(clientF func() (*composition.APIClient, error)) func([]string) ([]string, error) {
	return func(args []string) ([]string, error) {
		client, err := clientF()
		if err != nil {
			return nil, err
		}
		res, err := client.SearchCompositionRules(client.NewApiSearchCompositionRulesRequest(args[0]))
		if err != nil {
			return nil, err
		}
		ids := make([]string, len(res.Hits))
		for i, hit := range res.Hits {
			ids[i] = hit.ObjectID
		}
		return ids, nil
	}
}

// CompositionIDs completes the composition ID for the first positional argument.
func CompositionIDs(clientF func() (*composition.APIClient, error)) cobra.CompletionFunc {
	return completePositional(compositionIDFetcher(clientF))
}

// CompositionAndRuleIDs completes the composition ID for arg 0 and its rule IDs for arg 1.
func CompositionAndRuleIDs(clientF func() (*composition.APIClient, error)) cobra.CompletionFunc {
	return completePositional(compositionIDFetcher(clientF), ruleIDFetcher(clientF))
}

// CrawlerIDs returns a function to list the crawler IDs from the given crawler client.
func CrawlerIDs(
	clientF func() (*crawler.Client, error),
) func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		client, err := clientF()
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}
		items, err := client.ListAll("", "")
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}

		names := make([]string, 0, len(items))
		for _, crawler := range items {
			names = append(names, fmt.Sprintf("%s\t%s", crawler.ID, crawler.Name))
		}
		return names, cobra.ShellCompDirectiveNoFileComp
	}
}
