package common

import (
	"testing"

	"github.com/cufee/aftermath/internal/stats/frame"
)

func TestPresetValueSpotted(t *testing.T) {
	value, err := PresetValue(TagSpotted, frame.StatsFrame{
		Battles:        4,
		EnemiesSpotted: 6,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := value.Float(); got != 1.5 {
		t.Fatalf("PresetValue(TagSpotted) = %v, want 1.5", got)
	}
}
