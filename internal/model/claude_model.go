package model

// ClaudeModelAlias represents one of the three Claude model tiers used for
// per-phase model assignments in the SDD orchestrator.
//
// Only three values are valid: ClaudeModelOpus, ClaudeModelSonnet, ClaudeModelHaiku.
type ClaudeModelAlias string

const (
	// ClaudeModelOpus is the high-capability tier, best for architectural decisions
	// and orchestration. Maps to the current claude-opus-* family.
	ClaudeModelOpus ClaudeModelAlias = "opus"

	// ClaudeModelSonnet is the balanced tier, suitable for most SDD phases.
	// Maps to the current claude-sonnet-* family.
	ClaudeModelSonnet ClaudeModelAlias = "sonnet"

	// ClaudeModelHaiku is the lightweight tier, ideal for mechanical tasks like
	// archiving or simple copy work. Maps to the current claude-haiku-* family.
	ClaudeModelHaiku ClaudeModelAlias = "haiku"
)

// String returns the string representation of the alias.
func (a ClaudeModelAlias) String() string {
	return string(a)
}

// Valid reports whether the alias is one of the three known Claude model tiers.
func (a ClaudeModelAlias) Valid() bool {
	switch a {
	case ClaudeModelOpus, ClaudeModelSonnet, ClaudeModelHaiku:
		return true
	default:
		return false
	}
}

// ClaudeModelPresetBalanced returns the default model assignment table.
// It balances cost and capability for Claude sub-agents: architecture phases use opus;
// implementation and validation use sonnet; archiving uses haiku.
func ClaudeModelPresetBalanced() map[string]ClaudeModelAlias {
	return map[string]ClaudeModelAlias{
		"sdd-explore": ClaudeModelSonnet,
		"sdd-propose": ClaudeModelOpus,
		"sdd-spec":    ClaudeModelSonnet,
		"sdd-design":  ClaudeModelOpus,
		"sdd-tasks":   ClaudeModelSonnet,
		"sdd-apply":   ClaudeModelSonnet,
		"sdd-verify":  ClaudeModelSonnet,
		"sdd-archive": ClaudeModelHaiku,
		"default":     ClaudeModelSonnet,
	}
}

// ClaudeModelPresetPerformance returns a model assignment table optimised for
// output quality. Architecture, planning, and verification phases all use opus.
func ClaudeModelPresetPerformance() map[string]ClaudeModelAlias {
	return map[string]ClaudeModelAlias{
		"sdd-explore": ClaudeModelSonnet,
		"sdd-propose": ClaudeModelOpus,
		"sdd-spec":    ClaudeModelSonnet,
		"sdd-design":  ClaudeModelOpus,
		"sdd-tasks":   ClaudeModelSonnet,
		"sdd-apply":   ClaudeModelSonnet,
		"sdd-verify":  ClaudeModelOpus,
		"sdd-archive": ClaudeModelHaiku,
		"default":     ClaudeModelSonnet,
	}
}

// ClaudeModelPreset represents a named preset for Claude model assignments.
type ClaudeModelPreset string

const (
	ClaudePresetBalanced    ClaudeModelPreset = "balanced"
	ClaudePresetPerformance ClaudeModelPreset = "performance"
	ClaudePresetEconomy     ClaudeModelPreset = "economy"
	ClaudePresetCustom      ClaudeModelPreset = "custom"
)

// DetectClaudePreset reverse-maps a saved assignment map to a named preset.
// Returns ClaudePresetBalanced when saved is nil or empty.
// Returns the matching preset when saved is an exact key+value match.
// Returns ClaudePresetCustom otherwise.
func DetectClaudePreset(saved map[string]ClaudeModelAlias) ClaudeModelPreset {
	if len(saved) == 0 {
		return ClaudePresetBalanced
	}
	for preset, constructor := range map[ClaudeModelPreset]func() map[string]ClaudeModelAlias{
		ClaudePresetBalanced:    ClaudeModelPresetBalanced,
		ClaudePresetPerformance: ClaudeModelPresetPerformance,
		ClaudePresetEconomy:     ClaudeModelPresetEconomy,
	} {
		if mapsEqual(saved, constructor()) {
			return preset
		}
	}
	return ClaudePresetCustom
}

func mapsEqual(a, b map[string]ClaudeModelAlias) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// ClaudeModelPresetEconomy returns a model assignment table optimised for cost.
// Every phase uses sonnet except archive, which uses haiku.
func ClaudeModelPresetEconomy() map[string]ClaudeModelAlias {
	return map[string]ClaudeModelAlias{
		"sdd-explore": ClaudeModelSonnet,
		"sdd-propose": ClaudeModelSonnet,
		"sdd-spec":    ClaudeModelSonnet,
		"sdd-design":  ClaudeModelSonnet,
		"sdd-tasks":   ClaudeModelSonnet,
		"sdd-apply":   ClaudeModelSonnet,
		"sdd-verify":  ClaudeModelSonnet,
		"sdd-archive": ClaudeModelHaiku,
		"default":     ClaudeModelSonnet,
	}
}
