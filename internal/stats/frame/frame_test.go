package frame

import "testing"

func TestPerBattleRatios(t *testing.T) {
	stats := StatsFrame{
		Battles:         10,
		BattlesSurvived: 6,
		EnemiesSpotted:  14,
	}

	if got := stats.SurvivalRatio().Float(); got != 0.6 {
		t.Fatalf("SurvivalRatio() = %v, want 0.6", got)
	}
	if got := stats.Spots().Float(); got != 1.4 {
		t.Fatalf("Spots() = %v, want 1.4", got)
	}
}

func TestPerBattleRatiosRequireBattles(t *testing.T) {
	stats := StatsFrame{}

	if stats.SurvivalRatio() != InvalidValue {
		t.Fatal("SurvivalRatio() should be invalid without battles")
	}
	if stats.Spots() != InvalidValue {
		t.Fatal("Spots() should be invalid without battles")
	}
}
