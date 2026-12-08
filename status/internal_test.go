package status

import (
	"testing"

	"git.vsu.ru/ai/ups-agent/card"
)

func TestGetLastDiagnosticsDate(t *testing.T) {
	st := map[string]any{
		card.UpsSmartTestLastDiagnosticsDate: "2025-06-15",
	}
	if got := getLastDiagnosticsDate(st); got != "2025-06-15" {
		t.Errorf("getLastDiagnosticsDate() = %q, want %q", got, "2025-06-15")
	}

	if got := getLastDiagnosticsDate(map[string]any{}); got != "" {
		t.Errorf("getLastDiagnosticsDate() empty = %q, want empty", got)
	}

	// Non-string value should be ignored
	stBad := map[string]any{card.UpsSmartTestLastDiagnosticsDate: 12345}
	if got := getLastDiagnosticsDate(stBad); got != "" {
		t.Errorf("getLastDiagnosticsDate() non-string = %q, want empty", got)
	}
}

func TestGetOutputCurrent(t *testing.T) {
	st := map[string]any{
		card.UpsOutputCurrent: 15, // 1.5 A
	}
	if got := getOutputCurrent(st); got != 1.5 {
		t.Errorf("getOutputCurrent() = %v, want %v", got, 1.5)
	}

	if got := getOutputCurrent(map[string]any{}); got != 0.0 {
		t.Errorf("getOutputCurrent() empty = %v, want 0.0", got)
	}
}

func TestGetOutputFrequency(t *testing.T) {
	st := map[string]any{
		card.UpsSmartOutputFrequency: 500, // 50.0 Hz
	}
	if got := getOutputFrequency(st); got != "50.0 Гц" {
		t.Errorf("getOutputFrequency() = %q, want %q", got, "50.0 Гц")
	}

	if got := getOutputFrequency(map[string]any{}); got != "" {
		t.Errorf("getOutputFrequency() empty = %q, want empty", got)
	}
}

func TestGetOutputFrequencyThreePhase(t *testing.T) {
	st := map[string]any{
		card.UpsBaseInputPhase:            3,
		card.UpsThreePhaseOutputFrequency: 499, // 49.9 Hz
		card.UpsSmartOutputFrequency:      500, // should be ignored
	}
	if got := getOutputFrequency(st); got != "49.9 Гц" {
		t.Errorf("getOutputFrequency() three-phase = %q, want %q", got, "49.9 Гц")
	}
}

func TestGetOutputVoltageThreePhase(t *testing.T) {
	st := map[string]any{
		card.UpsBaseInputPhase:           3,
		card.UpsThreePhaseOutputVoltageR: 2200,
		card.UpsThreePhaseOutputVoltageS: 2210,
		card.UpsThreePhaseOutputVoltageT: 2190,
	}
	got := getOutputVoltageThreePhase(st)
	want := []string{"R: 220.0 В", "S: 221.0 В", "T: 219.0 В"}
	if len(got) != len(want) {
		t.Fatalf("getOutputVoltageThreePhase() len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("getOutputVoltageThreePhase()[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	// Single-phase should return empty
	if got := getOutputVoltageThreePhase(map[string]any{card.UpsBaseInputPhase: 1}); len(got) != 0 {
		t.Errorf("getOutputVoltageThreePhase() single-phase = %v, want empty", got)
	}
}

func TestGetOutputLoadThreePhase(t *testing.T) {
	st := map[string]any{
		card.UpsBaseInputPhase:                  3,
		card.UpsThreePhaseOutputLoadPercentageR: 350,
		card.UpsThreePhaseOutputLoadPercentageS: 400,
		card.UpsThreePhaseOutputLoadPercentageT: 380,
	}
	got := getOutputLoadThreePhase(st)
	want := []string{"R: 35.0%", "S: 40.0%", "T: 38.0%"}
	if len(got) != len(want) {
		t.Fatalf("getOutputLoadThreePhase() len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("getOutputLoadThreePhase()[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	// Single-phase should return empty
	if got := getOutputLoadThreePhase(map[string]any{card.UpsBaseInputPhase: 1}); len(got) != 0 {
		t.Errorf("getOutputLoadThreePhase() single-phase = %v, want empty", got)
	}
}

func TestGetOutputVoltageVolt(t *testing.T) {
	st := map[string]any{
		card.UpsSmartOutputVoltage: 2200, // 220.0 V
	}
	if got := getOutputVoltageVolt(st); got != 220.0 {
		t.Errorf("getOutputVoltageVolt() = %v, want %v", got, 220.0)
	}

	if got := getOutputVoltageVolt(map[string]any{}); got != 0.0 {
		t.Errorf("getOutputVoltageVolt() empty = %v, want 0.0", got)
	}
}
