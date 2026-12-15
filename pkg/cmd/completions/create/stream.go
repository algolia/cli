package create

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

	agentStudio "github.com/algolia/algoliasearch-client-go/v4/algolia/agent-studio"
	"github.com/algolia/cli/pkg/cmdutil"
)

func streamCompletion(parent context.Context, f *cmdutil.Factory, agentID, prompt string) (resultErr error) {
	client, err := f.AgentStudioClient()
	if err != nil {
		return err
	}
	text := agentStudio.NewTextPartV5(prompt, agentStudio.WithTextPartV5Type("text"))
	user := agentStudio.NewUserMessageV5("user", agentStudio.WithUserMessageV5Parts([]agentStudio.TextPartV5{*text}))
	msg := agentStudio.UserMessageV5AsMessageV5(user)
	messages := agentStudio.ArrayOfMessageV5AsMessagesUnion([]agentStudio.MessageV5{*msg})
	body := agentStudio.NewAgentCompletionRequest(agentStudio.WithAgentCompletionRequestMessages(*messages))
	req := client.NewApiCreateAgentCompletionRequest(agentID, agentStudio.COMPATIBILITY_MODE_AI_SDK_5, agentStudio.AgentCompletionRequestAsAgentCompletionRequestUnion(body)).WithStream(true)
	ctx, stop := signal.NotifyContext(parent, os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, completionTimeout)
	defer cancel()
	key, _ := f.Config.Profile().GetAPIKey()
	redact := func(err error) error {
		if err != nil && key != "" {
			return &redactedError{cause: err, key: key}
		}
		return err
	}
	decoder, err := client.CreateAgentCompletionStreamRaw(req, agentStudio.WithContext(ctx))
	if err != nil {
		return redact(err)
	}
	defer func() {
		if err := decoder.Close(); err != nil && resultErr == nil {
			resultErr = redact(err)
		}
	}()
	finished := false
	for decoder.Next() {
		data := decoder.Event().Data
		if bytes.Equal(bytes.TrimSpace(data), []byte("[DONE]")) {
			continue
		}
		var event struct {
			Type      string `json:"type"`
			ErrorText string `json:"errorText"`
		}
		if !json.Valid(data) || json.Unmarshal(data, &event) != nil || event.Type == "" {
			return errors.New("invalid completion stream event")
		}
		if event.Type == "error" {
			if event.ErrorText == "" {
				return errors.New("completion stream returned an error")
			}
			return redact(fmt.Errorf("completion stream error: %s", event.ErrorText))
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, data); err != nil {
			return fmt.Errorf("invalid completion stream event: %w", err)
		}
		compact.WriteByte('\n')
		n, err := f.IOStreams.Out.Write(compact.Bytes())
		if err == nil && n != compact.Len() {
			err = io.ErrShortWrite
		}
		if err != nil {
			return redact(fmt.Errorf("writing completion stream: %w", err))
		}
		if event.Type == "finish" {
			finished = true
		}
	}
	if err := decoder.Err(); err != nil {
		return redact(err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !finished {
		return errors.New("completion stream ended before finish event")
	}
	return nil
}
