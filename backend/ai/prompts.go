package ai

import _ "embed"

// SystemPrompt is the versioned analyst contract (backend/ai/prompts/).
// The scripted provider does not consume it — its refusals and narration
// implement the same rules in code — but the prompt is embedded so a real
// provider can be dropped in without plumbing changes (D-020).
//
//go:embed prompts/system.md
var SystemPrompt string
