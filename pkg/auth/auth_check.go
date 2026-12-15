package auth

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"reflect"
	"strings"

	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/config"
	"github.com/algolia/cli/pkg/utils"
)

var WriteAPIKeyDefaultACLs = []string{
	"search",
	"browse",
	"seeUnretrievableAttributes",
	"listIndexes",
	"analytics",
	"logs",
	"addObject",
	"deleteObject",
	"deleteIndex",
	"settings",
	"editSettings",
	"recommendation",
}

// errMissingACLs return an error with the missing ACLs
func errMissingACLs(missing []string) error {
	err := fmt.Sprintf("Missing API key ACL(s): %s\n", strings.Join(missing, ", "))
	err += "Edit your profile or use the `--api-key` flag to provide an API key with the missing ACLs.\n"
	err += "See https://www.algolia.com/doc/guides/security/api-keys/#rights-and-restrictions for more information"

	return errors.New(err)
}

// errAdminAPIKeyRequired is returned when the command requires an admin API Key
var errAdminAPIKeyRequired = errors.New(
	"this command requires an admin API key. Use the `--api-key` flag with a valid admin API key",
)

func DisableAuthCheck(cmd *cobra.Command) {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}

	cmd.Annotations["skipAuthCheck"] = "true"
}

func CheckAuth(cfg *config.Config) error {
	if cfg.Profile().Name == "" {
		cfg.Profile().LoadDefault()
	}

	_, err := cfg.Profile().GetApplicationID()
	if err != nil {
		return err
	}
	_, err = cfg.Profile().GetAPIKey()
	if err != nil {
		return err
	}

	return nil
}

func Remediation(err error) string {
	if errors.Is(err, config.ErrAPIKeyMissingFromKeychain) {
		return ""
	}
	if (errors.Is(err, config.ErrApplicationIDNotConfigured) || errors.Is(err, config.ErrAPIKeyNotConfigured)) &&
		LoadToken() != nil {
		return "You're signed in, but no application is selected.\nRun `algolia application select`, or pass --application-id."
	}

	return "Please run `algolia auth login` to get started."
}

func WithRemediation(err error) error {
	if !errors.Is(err, config.ErrApplicationIDNotConfigured) &&
		!errors.Is(err, config.ErrAPIKeyNotConfigured) {
		return err
	}

	hint := Remediation(err)
	if hint == "" {
		return err
	}

	return fmt.Errorf("%w\n%s", err, hint)
}

// CheckACLs check if the current profile has the right ACLs to execute the command
func CheckACLs(cmd *cobra.Command, f *cmdutil.Factory) error {
	baseURLFlag := cmd.Flags().Lookup("base-url")
	if baseURLFlag == nil {
		baseURLFlag = cmd.InheritedFlags().Lookup("base-url")
	}
	if baseURLFlag != nil && baseURLFlag.Changed && f.AgentStudioBaseURL == "" {
		return errors.New("--base-url cannot be empty")
	}
	if cmd.Annotations == nil {
		return nil
	}
	if cmd.Annotations["requires-base-url"] == "true" && f.AgentStudioBaseURL == "" {
		return cmdutil.FlagErrorf("this experimental command requires an explicit --base-url")
	}

	aclsAsString, ok := cmd.Annotations["acls"]
	if !ok {
		return nil
	}
	neededACLs := strings.Split(aclsAsString, ",")
	if f.AgentStudioBaseURL != "" {
		if _, err := cmdutil.ParseAgentStudioURL(f.AgentStudioBaseURL); err != nil {
			return err
		}
		flag := cmd.Flags().Lookup("search-hosts")
		if flag == nil {
			flag = cmd.InheritedFlags().Lookup("search-hosts")
		}
		hosts := f.Config.Profile().GetSearchHosts()
		if flag == nil || !flag.Changed || len(hosts) == 0 || !reflect.DeepEqual(hosts, f.Config.Profile().SearchHosts) {
			return errors.New("--base-url requires explicit --search-hosts for the API key ACL preflight (and no conflicting ALGOLIA_SEARCH_HOSTS)")
		}
		for _, host := range hosts {
			if !validAgentStudioPreflightHost(host) {
				return errors.New("invalid --search-hosts for Agent Studio ACL preflight; use HTTPS or loopback HTTP hosts without credentials, paths, or queries")
			}
		}
	}

	client, err := f.SearchClient()
	if err != nil {
		return err
	}
	_, err = client.ListApiKeys()
	if err == nil {
		return nil // Admin API Key, no need to check ACLs
	}

	// Command requires an admin API Key
	if utils.Contains(neededACLs, "admin") {
		return errAdminAPIKeyRequired
	}

	// Check the ACLs of the provided API Key
	key, err := f.Config.Profile().GetAPIKey()
	if err != nil {
		return err
	}
	apiKey, err := client.GetApiKey(client.NewApiGetApiKeyRequest(key))
	if err != nil {
		if f.AgentStudioBaseURL != "" {
			return errors.New(cmdutil.RedactCredential(err.Error(), key))
		}
		return err
	}

	var hasAcls []string
	for _, acl := range apiKey.Acl {
		hasAcls = append(hasAcls, string(acl))
	}

	missingACLs := utils.Differences(neededACLs, hasAcls)
	if len(missingACLs) > 0 {
		return errMissingACLs(missingACLs)
	}

	return nil
}

func validAgentStudioPreflightHost(host string) bool {
	host = strings.TrimSpace(host)
	if !strings.Contains(host, "://") {
		host = "https://" + host
	}
	u, err := url.Parse(host)
	if err != nil || u.Host == "" || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return false
	}
	if u.Scheme == "http" {
		ip := net.ParseIP(u.Hostname())
		return u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	}
	return true
}

func IsAuthCheckEnabled(cmd *cobra.Command) bool {
	switch cmd.Name() {
	case "help", "powershell", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
		return false
	}

	if cmd.Parent() != nil && cmd.Parent().Name() == "completion" {
		return false
	}

	for c := cmd; c.Parent() != nil; c = c.Parent() {
		if c.Annotations != nil && c.Annotations["skipAuthCheck"] == "true" {
			return false
		}
	}

	return true
}
