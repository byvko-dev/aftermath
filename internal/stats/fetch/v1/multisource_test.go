package fetch

import (
	"context"
	"net/http/httptrace"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cufee/aftermath/internal/database"
	"github.com/cufee/aftermath/internal/database/models"
	"github.com/cufee/aftermath/internal/external/wargaming"
	"github.com/cufee/aftermath/internal/stats/frame"
	"github.com/cufee/am-wg-proxy-next/v2/types"
	"github.com/stretchr/testify/require"
)

func TestSessionTotalsWithCleanBaselineAndNewTank(t *testing.T) {
	c := multiSourceClient{database: totalsDB{}, wargaming: totalsWG{}, retriesPerRequest: 1}
	session, career, err := c.SessionStats(context.Background(), "123", time.Now())
	require.NoError(t, err)
	require.Equal(t, frame.ValueInt(10), career.RegularBattles.Battles)
	require.Equal(t, frame.ValueInt(5), career.RegularBattles.BattlesWon)
	require.Equal(t, frame.ValueInt(4), session.RegularBattles.Battles)
	require.Equal(t, frame.ValueInt(8000), session.RegularBattles.DamageDealt)
	require.Equal(t, frame.ValueInt(2), session.RegularBattles.BattlesWon)
	require.Len(t, session.RegularBattles.Vehicles, 2)
	require.Equal(t, frame.ValueInt(2), session.RegularBattles.Vehicles["2"].Battles)
	require.Equal(t, frame.ValueInt(4000), session.RegularBattles.Vehicles["2"].DamageDealt)
	require.Equal(t, frame.ValueInt(2), session.RatingBattles.Battles)
	require.Equal(t, frame.ValueInt(1), session.RatingBattles.BattlesWon)
	require.Equal(t, frame.ValueInt(4000), session.RatingBattles.DamageDealt)
}

func TestSessionFailsWithoutVehicleSnapshots(t *testing.T) {
	c := multiSourceClient{database: failedVehiclesDB{}, wargaming: totalsWG{}, retriesPerRequest: 1}
	_, _, err := c.SessionStats(t.Context(), "123", time.Now())
	require.ErrorIs(t, err, context.DeadlineExceeded)
}

type failedVehiclesDB struct{ totalsDB }

func (failedVehiclesDB) GetVehicleSnapshots(context.Context, string, []string, models.SnapshotType, ...database.Query) ([]models.VehicleSnapshot, error) {
	return nil, context.DeadlineExceeded
}

func TestAccountWithoutBattlesPeriod(t *testing.T) {
	stats := WargamingToStats(types.RealmEurope, types.ExtendedAccount{CreatedAt: 1700000000}, types.ClanMember{}, nil)
	require.Equal(t, stats.PeriodStart, stats.PeriodEnd)
}

type totalsDB struct{ database.Client }

func (totalsDB) GetAccountSnapshots(context.Context, []string, models.SnapshotType, ...database.Query) ([]models.AccountSnapshot, error) {
	return []models.AccountSnapshot{{
		RegularBattles: frame.StatsFrame{Battles: 10, BattlesWon: 5, DamageDealt: 10000},
		RatingBattles:  frame.StatsFrame{Battles: 18, BattlesWon: 9, DamageDealt: 16000},
	}}, nil
}
func (totalsDB) GetVehicleSnapshots(context.Context, string, []string, models.SnapshotType, ...database.Query) ([]models.VehicleSnapshot, error) {
	return []models.VehicleSnapshot{
		{VehicleID: "1", Stats: frame.StatsFrame{Battles: 10, BattlesWon: 5, DamageDealt: 10000}},
	}, nil
}
func (totalsDB) UpsertAccounts(context.Context, ...*models.Account) error { return nil }

type totalsWG struct{ wargaming.Client }

func (totalsWG) RealmFromID(string) (types.Realm, bool) { return types.RealmEurope, true }
func (totalsWG) AccountByID(context.Context, types.Realm, string, ...types.Option) (types.ExtendedAccount, error) {
	var account types.ExtendedAccount
	account.Statistics.Rating = types.StatsFrame{Battles: 20, Wins: 10, DamageDealt: 20000}
	return account, nil
}
func (totalsWG) BatchAccountClan(context.Context, types.Realm, []string, ...types.Option) (map[string]types.ClanMember, error) {
	return map[string]types.ClanMember{"123": {}}, nil
}
func (totalsWG) AccountVehicles(context.Context, types.Realm, string, []string, ...types.Option) ([]types.VehicleStatsFrame, error) {
	return []types.VehicleStatsFrame{
		{TankID: 1, Stats: types.StatsFrame{Battles: 12, Wins: 6, DamageDealt: 14000}},
		{TankID: 2, Stats: types.StatsFrame{Battles: 2, Wins: 1, DamageDealt: 4000}},
	}, nil
}

type sessionWG struct {
	totalsWG
	accounts, tanks, clans int
}

func (w *sessionWG) AccountVehicles(ctx context.Context, realm types.Realm, id string, ids []string, opts ...types.Option) ([]types.VehicleStatsFrame, error) {
	w.tanks++
	if trace := httptrace.ContextClientTrace(ctx); trace != nil {
		trace.GetConn("api.wotblitz.eu:443")
	}
	time.Sleep(350 * time.Millisecond)
	vehicles, err := w.totalsWG.AccountVehicles(ctx, realm, id, ids, opts...)
	vehicles[1].Stats.Battles += w.tanks - 1
	return vehicles, err
}

func (w *sessionWG) AccountByID(ctx context.Context, realm types.Realm, id string, opts ...types.Option) (types.ExtendedAccount, error) {
	w.accounts++
	time.Sleep(200 * time.Millisecond)
	account, err := w.totalsWG.AccountByID(ctx, realm, id, opts...)
	account.Statistics.Rating.Battles += w.accounts - 1
	return account, err
}

func (w *sessionWG) BatchAccountClan(_ context.Context, _ types.Realm, ids []string, _ ...types.Option) (map[string]types.ClanMember, error) {
	w.clans++
	return map[string]types.ClanMember{ids[0]: {ClanID: w.clans, Clan: types.Clan{Tag: "TAG"}}}, nil
}

type sessionDB struct {
	totalsDB
	averages, writes int
}

func (d *sessionDB) GetVehicleAverages(context.Context, []string) (map[string]frame.StatsFrame, error) {
	d.averages++
	return map[string]frame.StatsFrame{"1": {Battles: 10, BattlesWon: 5, DamageDealt: 10000, Frags: 10, EnemiesSpotted: 10, DroppedCapturePoints: 10}}, nil
}

func (d *sessionDB) UpsertAccounts(context.Context, ...*models.Account) error {
	d.writes++
	return nil
}

func TestFreshSessionRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		wg, db := &sessionWG{}, &sessionDB{}
		c, err := NewMultiSourceClient(wg, nil, db)
		require.NoError(t, err)
		start := time.Now()
		session, career, err := c.SessionStats(t.Context(), "123", start, WithWN8(), WithoutClan())
		require.NoError(t, err)
		synctest.Wait()
		require.Equal(t, 350*time.Millisecond, time.Since(start), "account and tank downloads should overlap")
		require.Zero(t, wg.clans)
		require.Zero(t, db.writes)
		require.Equal(t, 1, db.averages)
		require.Equal(t, frame.ValueInt(1125), career.RegularBattles.WN8())
		require.Greater(t, session.RegularBattles.WN8().Float(), career.RegularBattles.WN8().Float())

		for i, clan := range []string{"1", "1", "2"} {
			if i == 2 {
				time.Sleep(5 * time.Minute)
			}
			stats, _, err := c.SessionStats(t.Context(), "123", time.Now())
			require.NoError(t, err)
			synctest.Wait()
			require.Equal(t, frame.ValueInt(5+i), stats.RegularBattles.Battles)
			require.Equal(t, frame.ValueInt(3+i), stats.RatingBattles.Battles)
			require.Equal(t, clan, stats.Account.ClanID)
			require.Equal(t, "TAG", stats.Account.ClanTag)
		}
		require.Equal(t, 2, wg.clans)
		require.Equal(t, 2, db.writes)
	})
}
