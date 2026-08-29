package replay

import "testing"

func TestPlayerFromDataUsesEnemiesSpotted(t *testing.T) {
	player := playerFromData(battleResults{}, playerInfo{}, playerResultsInfo{
		EnemiesSpotted: 3,
		DamageAssisted: 900,
	})

	if got := player.Performance.EnemiesSpotted.Float(); got != 3 {
		t.Fatalf("EnemiesSpotted = %v, want 3", got)
	}
}
