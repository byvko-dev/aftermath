package fetch

import (
	"context"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/external/wargaming"
	"github.com/cufee/aftermath/internal/stats/frame"
	"github.com/cufee/am-wg-proxy-next/v2/types"
	"github.com/stretchr/testify/require"
)

func TestAddWN8OnlyWeightsVehiclesWithAvailableWN8(t *testing.T) {
	rated := frame.StatsFrame{Battles: 10}
	rated.SetWN8(1000)

	zeroRated := frame.StatsFrame{Battles: 10}
	unrated := frame.StatsFrame{Battles: 80}

	stats := AccountStatsOverPeriod{
		RegularBattles: StatsWithVehicles{
			Vehicles: map[string]frame.VehicleStatsFrame{
				"rated":     {StatsFrame: &rated},
				"zeroRated": {StatsFrame: &zeroRated},
				"unrated":   {StatsFrame: &unrated},
			},
		},
	}
	stats.AddWN8(map[string]frame.StatsFrame{
		"rated": {},
		"zeroRated": {
			Battles:              10,
			BattlesWon:           5,
			DamageDealt:          10_000,
			Frags:                10,
			EnemiesSpotted:       10,
			DroppedCapturePoints: 10,
		},
		"unrated": {},
	})

	if got := stats.RegularBattles.WN8().Float(); got != 500 {
		t.Fatalf("expected WN8 500 from rated vehicles, got %v", got)
	}
}

type currentPlayer struct{ wargaming.Client }

func (currentPlayer) RealmFromID(string) (types.Realm, bool) { return types.RealmEurope, true }
func (currentPlayer) AccountByID(context.Context, types.Realm, string, ...types.Option) (types.ExtendedAccount, error) {
	return types.ExtendedAccount{}, nil
}
func (currentPlayer) AccountClan(context.Context, types.Realm, string, ...types.Option) (types.ClanMember, error) {
	return types.ClanMember{}, nil
}
func (currentPlayer) AccountVehicles(_ context.Context, _ types.Realm, _ string, ids []string, _ ...types.Option) ([]types.VehicleStatsFrame, error) {
	vehicles := []types.VehicleStatsFrame{{TankID: 1, Stats: types.StatsFrame{Battles: 12, Wins: 7}}}
	if ids == nil {
		vehicles = append(vehicles, types.VehicleStatsFrame{TankID: 2, Stats: types.StatsFrame{Battles: 30, Wins: 20}})
	}
	return vehicles, nil
}

type sessionHistory struct{ database.Client }

func (sessionHistory) UpsertAccounts(context.Context, ...*models.Account) error { return nil }
func (sessionHistory) GetAccountSnapshots(context.Context, []string, models.SnapshotType, ...database.Query) ([]models.AccountSnapshot, error) {
	return []models.AccountSnapshot{{RegularBattles: frame.StatsFrame{Battles: 40, BattlesWon: 25}}}, nil
}
func (sessionHistory) GetVehicleSnapshots(_ context.Context, _ string, ids []string, _ models.SnapshotType, _ ...database.Query) ([]models.VehicleSnapshot, error) {
	return []models.VehicleSnapshot{{VehicleID: "1", Stats: frame.StatsFrame{Battles: 10, BattlesWon: 5}}}, nil
}

func TestSessionComparisonUsesMatchingSnapshot(t *testing.T) {
	client, err := NewMultiSourceClient(currentPlayer{}, nil, sessionHistory{})
	require.NoError(t, err)
	for _, tc := range []struct {
		options       []StatsOption
		battles, wins frame.ValueInt
	}{{nil, 40, 25}, {[]StatsOption{WithVehicleIDs("1")}, 10, 5}} {
		session, previous, err := client.SessionStats(t.Context(), "618150601", time.Now(), tc.options...)
		require.NoError(t, err)
		require.Equal(t, frame.ValueInt(2), session.RegularBattles.Battles)
		require.Equal(t, tc.battles, previous.RegularBattles.Battles)
		require.Equal(t, tc.wins, previous.RegularBattles.BattlesWon)
	}
}
