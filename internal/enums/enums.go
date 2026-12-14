// Package enums provides canonical enum values shared across the codebase.
// This is the single source of truth for valid agents and multiplexers.
package enums

// ValidAgents is the canonical set of valid agent names.
// Used by CLI and config file validation.
var ValidAgents = []string{"codex", "opencode", "claude", "copilot", "agy", "bash"}

// ValidMultiplexers is the canonical set of valid multiplexer names.
// Used by CLI and config file validation.
var ValidMultiplexers = []string{"tmux", "zellij", "herdr-tui", "rex", "herdr-core"}

const (
	UsePromptPositionBefore = "before"
	UsePromptPositionAfter  = "after"
)

// ValidUsePromptPositions is the canonical set of saved-prompt placements.
// Used by CLI and config file validation.
var ValidUsePromptPositions = []string{UsePromptPositionBefore, UsePromptPositionAfter}

// DefaultIsolationRuntime is the runtime selected when none is configured.
const DefaultIsolationRuntime = "docker"

// ValidIsolationRuntimes is the canonical set of supported isolation runtimes.
var ValidIsolationRuntimes = []string{DefaultIsolationRuntime}

// ValidSlugifyReasoningLevels is the canonical list of reasoning effort levels for slugify.
// Slugify uses a lightweight title-generation call, so it intentionally excludes max and ultra.
var ValidSlugifyReasoningLevels = []string{"none", "minimal", "low", "medium", "high", "xhigh"}
