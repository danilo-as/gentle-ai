package model

import (
	"testing"
)

func TestDetectClaudePreset_NilReturnsBalanced(t *testing.T) {
	got := DetectClaudePreset(nil)
	if got != ClaudePresetBalanced {
		t.Fatalf("got %v, want %v", got, ClaudePresetBalanced)
	}
}

func TestDetectClaudePreset_EmptyReturnsBalanced(t *testing.T) {
	got := DetectClaudePreset(map[string]ClaudeModelAlias{})
	if got != ClaudePresetBalanced {
		t.Fatalf("got %v, want %v", got, ClaudePresetBalanced)
	}
}

func TestDetectClaudePreset_ExactBalancedReturnsBalanced(t *testing.T) {
	got := DetectClaudePreset(ClaudeModelPresetBalanced())
	if got != ClaudePresetBalanced {
		t.Fatalf("got %v, want %v", got, ClaudePresetBalanced)
	}
}

func TestDetectClaudePreset_ExactPerformanceReturnsPerformance(t *testing.T) {
	got := DetectClaudePreset(ClaudeModelPresetPerformance())
	if got != ClaudePresetPerformance {
		t.Fatalf("got %v, want %v", got, ClaudePresetPerformance)
	}
}

func TestDetectClaudePreset_ExactEconomyReturnsEconomy(t *testing.T) {
	got := DetectClaudePreset(ClaudeModelPresetEconomy())
	if got != ClaudePresetEconomy {
		t.Fatalf("got %v, want %v", got, ClaudePresetEconomy)
	}
}

func TestDetectClaudePreset_OneValueDifferentReturnsCustom(t *testing.T) {
	// Change sdd-propose from opus to haiku — this breaks balanced, performance, and economy.
	saved := ClaudeModelPresetBalanced()
	saved["sdd-propose"] = ClaudeModelHaiku
	got := DetectClaudePreset(saved)
	if got != ClaudePresetCustom {
		t.Fatalf("got %v, want %v", got, ClaudePresetCustom)
	}
}

func TestDetectClaudePreset_PartialMapReturnsCustom(t *testing.T) {
	// Only one phase present — missing phases mean it can't match any preset exactly.
	saved := map[string]ClaudeModelAlias{
		"sdd-apply": ClaudeModelSonnet,
	}
	got := DetectClaudePreset(saved)
	if got != ClaudePresetCustom {
		t.Fatalf("got %v, want %v", got, ClaudePresetCustom)
	}
}
