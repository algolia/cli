package create

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"
	"github.com/spf13/cobra"

	"github.com/algolia/cli/pkg/cmdutil"
	"github.com/algolia/cli/pkg/validators"
)

// completionTimeout is generous because agent tools and LLM calls can be slow,
// and a client timeout would trigger a retry that re-runs the same completion.
const completionTimeout = 5 * time.Minute

// NewCreateCmd returns a non-streaming single-turn completion command.
func NewCreateCmd(f *cmdutil.Factory) *cobra.Command {
	printFlags := cmdutil.NewPrintFlags().WithDefaultOutput("json")
	var stream bool
	cmd := &cobra.Command{
		Use:         "create <agent-id> <prompt>",
		Short:       "Create an Agent Studio completion",
		Long:        "Send a single user message. By default, print the complete JSON response. With --stream, print AI SDK 5 events as newline-delimited JSON; errors return a nonzero exit status and output may be partial. Server-side agent tools may run. Tool approval requests are returned and are not automatically approved or continued.",
		Args:        validators.ExactArgsWithMsg(2, "agentstudio completions create requires an <agent-id> and <prompt>."),
		Annotations: map[string]string{"acls": "search"},
		Example:     `$ algolia agentstudio completions create 11111111-1111-4111-8111-111111111111 "Hello"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(args[0]) == "" || strings.TrimSpace(args[1]) == "" {
				return cmdutil.FlagErrorf("agent ID and prompt must not be empty")
			}
			if stream {
				for _, flag := range []string{"output", "template", "allow-missing-template-keys"} {
					if cmd.Flags().Changed(flag) {
						return cmdutil.FlagErrorf("--stream cannot be combined with --%s", flag)
					}
				}
				return streamCompletion(cmd.Context(), f, args[0], args[1])
			}
			printer, err := printFlags.ToPrinter()
			if err != nil {
				return err
			}
			client, err := f.AgentStudioClient()
			if err != nil {
				return err
			}
			user := agentStudio.NewUserMessageV4("user", args[1])
			message := agentStudio.UserMessageV4AsMessageV4(user)
			messages := agentStudio.ArrayOfMessageV4AsMessagesUnion([]agentStudio.MessageV4{*message})
			body := agentStudio.NewAgentCompletionRequest(agentStudio.WithAgentCompletionRequestMessages(*messages))
			req := client.NewApiCreateAgentCompletionRequest(args[0], agentStudio.COMPATIBILITY_MODE_AI_SDK_4, agentStudio.AgentCompletionRequestAsAgentCompletionRequestUnion(body)).WithStream(false)
			f.IOStreams.StartProgressIndicatorWithLabel("Creating completion")
			response, bodyBytes, err := client.CreateAgentCompletionWithHTTPInfo(
				req,
				agentStudio.WithReadTimeout(completionTimeout),
				agentStudio.WithWriteTimeout(completionTimeout),
			)
			f.IOStreams.StopProgressIndicator()
			if response != nil && response.Body != nil {
				defer response.Body.Close()
			}
			if err == nil && response == nil {
				err = fmt.Errorf("completion API returned no response")
			}
			if err == nil && response.StatusCode >= 300 {
				var details struct {
					Message string `json:"message"`
				}
				_ = json.Unmarshal(bodyBytes, &details)
				if details.Message == "" {
					err = fmt.Errorf("completion API returned HTTP %d", response.StatusCode)
				} else {
					err = fmt.Errorf("completion API returned HTTP %d: %s", response.StatusCode, details.Message)
				}
			}
			if err != nil {
				key, keyErr := f.Config.Profile().GetAPIKey()
				if keyErr == nil && key != "" {
					return &redactedError{cause: err, key: key}
				}
				return err
			}
			if !json.Valid(bodyBytes) {
				return fmt.Errorf("completion API returned invalid JSON")
			}
			decoder := json.NewDecoder(bytes.NewReader(bodyBytes))
			decoder.UseNumber()
			var result any
			if err := decoder.Decode(&result); err != nil {
				return fmt.Errorf("cannot decode completion response: %w", err)
			}
			return printer.Print(f.IOStreams, result)
		},
	}
	cmd.Flags().BoolVar(&stream, "stream", false, "Stream AI SDK 5 events as newline-delimited JSON")
	printFlags.AddFlags(cmd)
	return cmd
}

type redactedError struct {
	cause error
	key   string
}

func (e *redactedError) Error() string {
	message := e.cause.Error()
	encoded, _ := json.Marshal(e.key)
	for _, value := range []string{e.key, url.QueryEscape(e.key), url.PathEscape(e.key), string(encoded[1 : len(encoded)-1])} {
		message = strings.ReplaceAll(message, value, "[REDACTED]")
	}
	return message
}

func (e *redactedError) Unwrap() error { return e.cause }
