package ai

import (
	"context"
	"fmt"
)

// Suggest generates an AI suggestion for a given command context.
// Returns empty string if no provider is available.
func Suggest(provider Provider, commandName, aiHint string, params map[string]string) string {
	if provider == nil {
		return ""
	}
	prompt := fmt.Sprintf(
		"The user is about to run: %s\nContext: %s\nParameters: %v\n\nGive a brief, practical suggestion or warning (2-3 sentences max).",
		commandName, aiHint, params,
	)
	ctx := context.Background()
	result, err := provider.Ask(ctx, prompt)
	if err != nil {
		return fmt.Sprintf("(AI error: %v)", err)
	}
	return result
}
