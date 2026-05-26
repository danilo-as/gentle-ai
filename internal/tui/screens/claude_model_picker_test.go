package screens

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

// --- T3: NewClaudeModelPickerState(saved) constructor tests ---

func TestNewClaudeModelPickerState_NilSavedDefaultsToBalanced(t *testing.T) {
	state := NewClaudeModelPickerState(nil)

	if state.Preset != ClaudePresetBalanced {
		t.Fatalf("Preset = %v, want %v", state.Preset, ClaudePresetBalanced)
	}
	if state.InCustomMode {
		t.Fatal("InCustomMode = true, want false")
	}
}

func TestNewClaudeModelPickerState_PerformancePresetDetected(t *testing.T) {
	saved := model.ClaudeModelPresetPerformance()
	state := NewClaudeModelPickerState(saved)

	if state.Preset != ClaudePresetPerformance {
		t.Fatalf("Preset = %v, want %v", state.Preset, ClaudePresetPerformance)
	}
	if state.InCustomMode {
		t.Fatal("InCustomMode = true, want false")
	}
	// For a named preset, CustomAssignments mirrors the preset constructor (authoritative).
	expected := model.ClaudeModelPresetPerformance()
	for phase, want := range expected {
		if got := state.CustomAssignments[phase]; got != want {
			t.Fatalf("CustomAssignments[%q] = %v, want %v", phase, got, want)
		}
	}
}

func TestNewClaudeModelPickerState_PartialMapFillsMissingFromBalanced(t *testing.T) {
	// Only provide some phases — missing ones must be filled from balanced.
	saved := map[string]model.ClaudeModelAlias{
		"sdd-apply": model.ClaudeModelOpus,
	}
	state := NewClaudeModelPickerState(saved)

	// Partial map does not match any preset → custom.
	if state.Preset != ClaudePresetCustom {
		t.Fatalf("Preset = %v, want %v", state.Preset, ClaudePresetCustom)
	}
	// sdd-apply is preserved.
	if state.CustomAssignments["sdd-apply"] != model.ClaudeModelOpus {
		t.Fatalf("sdd-apply = %v, want opus", state.CustomAssignments["sdd-apply"])
	}
	// A missing phase is filled from balanced.
	balanced := model.ClaudeModelPresetBalanced()
	for _, phase := range claudePhases {
		if phase == "sdd-apply" {
			continue
		}
		want := balanced[phase]
		got := state.CustomAssignments[phase]
		if got != want {
			t.Fatalf("CustomAssignments[%q] = %v, want %v (from balanced)", phase, got, want)
		}
	}
}

func TestNewClaudeModelPickerState_LegacyPhaseDropped(t *testing.T) {
	saved := model.ClaudeModelPresetBalanced()
	saved["legacy-phase"] = model.ClaudeModelSonnet
	state := NewClaudeModelPickerState(saved)

	if _, ok := state.CustomAssignments["legacy-phase"]; ok {
		t.Fatal("legacy-phase should be dropped from CustomAssignments")
	}
}

func TestNewClaudeModelPickerState_UnknownAliasReplacedFromBalanced(t *testing.T) {
	saved := model.ClaudeModelPresetBalanced()
	saved["sdd-apply"] = "gpt4" // unknown alias
	state := NewClaudeModelPickerState(saved)

	balanced := model.ClaudeModelPresetBalanced()
	if state.CustomAssignments["sdd-apply"] != balanced["sdd-apply"] {
		t.Fatalf("sdd-apply = %v, want %v (balanced default for unknown alias)",
			state.CustomAssignments["sdd-apply"], balanced["sdd-apply"])
	}
}

func TestNewClaudeModelPickerState_AllUnknownAliasesFallbackToBalancedCustom(t *testing.T) {
	saved := map[string]model.ClaudeModelAlias{}
	for _, phase := range claudePhases {
		saved[phase] = "gpt4"
	}
	state := NewClaudeModelPickerState(saved)

	// Detection runs against the RAW saved map (with unknown aliases) → preset is custom.
	// Normalization then fills every phase from balanced defaults, so no unknown alias is retained.
	if state.Preset != ClaudePresetCustom {
		t.Fatalf("Preset = %q, want %q (detection on raw saved map with unknown aliases)", state.Preset, ClaudePresetCustom)
	}
	for _, phase := range claudePhases {
		if !state.CustomAssignments[phase].Valid() {
			t.Fatalf("CustomAssignments[%q] = %q is not a valid alias", phase, state.CustomAssignments[phase])
		}
	}
}

// --- T5: Current preset indicator render tests ---

func TestRenderPresetList_ShowsCurrentLine_Performance(t *testing.T) {
	state := NewClaudeModelPickerState(model.ClaudeModelPresetPerformance())
	rendered := RenderClaudeModelPicker(state, 0)

	if !contains(rendered, "Current: performance") {
		t.Fatalf("expected 'Current: performance' in rendered output, got:\n%s", rendered)
	}
}

func TestRenderPresetList_ShowsCurrentBalanced_OnNilSaved(t *testing.T) {
	state := NewClaudeModelPickerState(nil)
	rendered := RenderClaudeModelPicker(state, 0)

	if !contains(rendered, "Current: balanced") {
		t.Fatalf("expected 'Current: balanced' in rendered output, got:\n%s", rendered)
	}
}

func TestRenderPresetList_IndicatorTracksDetectedPresetNotRadioFocus(t *testing.T) {
	// Saved is economy; radio focus is on balanced (cursor=0).
	state := NewClaudeModelPickerState(model.ClaudeModelPresetEconomy())
	rendered := RenderClaudeModelPicker(state, 0)

	if !contains(rendered, "Current: economy") {
		t.Fatalf("expected 'Current: economy' in rendered output, got:\n%s", rendered)
	}
}

func TestRenderCustomPhaseList_NoCurrentLine(t *testing.T) {
	saved := map[string]model.ClaudeModelAlias{
		"sdd-apply": model.ClaudeModelOpus,
	}
	state := NewClaudeModelPickerState(saved)
	state.InCustomMode = true
	rendered := RenderClaudeModelPicker(state, 0)

	if contains(rendered, "Current:") {
		t.Fatalf("expected no 'Current:' line in custom mode, got:\n%s", rendered)
	}
}

// contains strips ANSI escape codes before searching.
func contains(s, substr string) bool {
	return containsRaw(stripANSI(s), substr)
}

func containsRaw(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && searchString(s, substr))
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// stripANSI removes ANSI escape sequences from s.
func stripANSI(s string) string {
	var result []byte
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			i += 2
			for i < len(s) && s[i] != 'm' {
				i++
			}
			i++ // skip 'm'
			continue
		}
		result = append(result, s[i])
		i++
	}
	return string(result)
}

// --- InitialCursor: cursor should land on the detected preset row, not on idx 0. ---

func TestClaudeModelPickerState_InitialCursor_Balanced(t *testing.T) {
	state := NewClaudeModelPickerState(model.ClaudeModelPresetBalanced())
	if got := state.InitialCursor(); got != 0 {
		t.Fatalf("InitialCursor() = %d, want 0 (balanced)", got)
	}
}

func TestClaudeModelPickerState_InitialCursor_Performance(t *testing.T) {
	state := NewClaudeModelPickerState(model.ClaudeModelPresetPerformance())
	if got := state.InitialCursor(); got != 1 {
		t.Fatalf("InitialCursor() = %d, want 1 (performance)", got)
	}
}

func TestClaudeModelPickerState_InitialCursor_Economy(t *testing.T) {
	state := NewClaudeModelPickerState(model.ClaudeModelPresetEconomy())
	if got := state.InitialCursor(); got != 2 {
		t.Fatalf("InitialCursor() = %d, want 2 (economy)", got)
	}
}

func TestClaudeModelPickerState_InitialCursor_Custom(t *testing.T) {
	saved := model.ClaudeModelPresetBalanced()
	saved["sdd-apply"] = model.ClaudeModelOpus
	state := NewClaudeModelPickerState(saved)
	if got := state.InitialCursor(); got != 3 {
		t.Fatalf("InitialCursor() = %d, want 3 (custom)", got)
	}
}

func TestClaudeModelPickerState_InitialCursor_NilSavedFallsBackToBalanced(t *testing.T) {
	state := NewClaudeModelPickerState(nil)
	if got := state.InitialCursor(); got != 0 {
		t.Fatalf("InitialCursor() = %d, want 0 (nil → balanced)", got)
	}
}

func TestNewClaudeModelPickerState_InCustomModeAlwaysFalse(t *testing.T) {
	cases := []map[string]model.ClaudeModelAlias{
		nil,
		model.ClaudeModelPresetBalanced(),
		model.ClaudeModelPresetPerformance(),
		{"sdd-apply": model.ClaudeModelOpus},
	}
	for _, saved := range cases {
		state := NewClaudeModelPickerState(saved)
		if state.InCustomMode {
			t.Fatalf("InCustomMode should always be false at construction, got true for %v", saved)
		}
	}
}
