package blackboard

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/render/assets"
	"github.com/cufee/aftermath/internal/render/common"
	renderv1 "github.com/cufee/aftermath/internal/render/v1"
	statscommon "github.com/cufee/aftermath/internal/stats/client/common"
	statsclient "github.com/cufee/aftermath/internal/stats/client/v2"
	periodprep "github.com/cufee/aftermath/internal/stats/prepare/period/v1"
	periodrender "github.com/cufee/aftermath/internal/stats/render/period/v2"
	sessionrender "github.com/cufee/aftermath/internal/stats/render/session/v2"
	"github.com/cufee/aftermath/tests"
	"github.com/cufee/am-wg-proxy-next/v2/types"
	"golang.org/x/text/language"
)

func TestSelectPresetBoundaries(t *testing.T) {
	// Winter UTC reference: 2026-01-15
	//   NA (America/Chicago, UTC-6): 12:00 UTC -> 06:00 CT, 22:00 UTC -> 16:00 CT, 02:30 UTC -> 20:30 CT
	//   EU (Europe/Berlin,  UTC+1): 05:00 UTC -> 06:00 CET, 15:00 UTC -> 16:00 CET, 19:30 UTC -> 20:30 CET
	//   ASIA (Asia/Singapore, UTC+8): 22:00 UTC -> 06:00 SGT, 08:00 UTC -> 16:00 SGT, 12:30 UTC -> 20:30 SGT
	cases := []struct {
		name     string
		realm    types.Realm
		utc      time.Time
		wantKey  timePreset
		wantHour int
		wantMin  int
	}{
		{"NA just before morning", types.RealmNorthAmerica, time.Date(2026, 1, 15, 11, 59, 0, 0, time.UTC), presetNight, 5, 59},
		{"NA morning start", types.RealmNorthAmerica, time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC), presetMorning, 6, 0},
		{"NA just before golden", types.RealmNorthAmerica, time.Date(2026, 1, 15, 21, 59, 0, 0, time.UTC), presetMorning, 15, 59},
		{"NA golden start", types.RealmNorthAmerica, time.Date(2026, 1, 15, 22, 0, 0, 0, time.UTC), presetGoldenHour, 16, 0},
		{"NA just before night", types.RealmNorthAmerica, time.Date(2026, 1, 16, 2, 29, 0, 0, time.UTC), presetGoldenHour, 20, 29},
		{"NA night start", types.RealmNorthAmerica, time.Date(2026, 1, 16, 2, 30, 0, 0, time.UTC), presetNight, 20, 30},
		{"NA summer DST golden", types.RealmNorthAmerica, time.Date(2026, 7, 15, 21, 0, 0, 0, time.UTC), presetGoldenHour, 16, 0},
		{"EU morning", types.RealmEurope, time.Date(2026, 1, 15, 7, 30, 0, 0, time.UTC), presetMorning, 8, 30},
		{"EU summer DST golden", types.RealmEurope, time.Date(2026, 7, 15, 15, 0, 0, 0, time.UTC), presetGoldenHour, 17, 0},
		{"EU night", types.RealmEurope, time.Date(2026, 1, 15, 21, 0, 0, 0, time.UTC), presetNight, 22, 0},
		{"ASIA morning", types.RealmAsia, time.Date(2026, 1, 15, 0, 30, 0, 0, time.UTC), presetMorning, 8, 30},
		{"ASIA golden", types.RealmAsia, time.Date(2026, 1, 15, 8, 40, 0, 0, time.UTC), presetGoldenHour, 16, 40},
		{"ASIA night", types.RealmAsia, time.Date(2026, 1, 15, 15, 10, 0, 0, time.UTC), presetNight, 23, 10},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec, local := selectPreset(tc.realm, tc.utc)
			if spec.key != tc.wantKey {
				t.Fatalf("selectPreset(%v, %v) preset = %q, want %q (local=%v)", tc.realm, tc.utc, spec.key, tc.wantKey, local)
			}
			if local.Hour() != tc.wantHour || local.Minute() != tc.wantMin {
				t.Fatalf("local time = %02d:%02d, want %02d:%02d", local.Hour(), local.Minute(), tc.wantHour, tc.wantMin)
			}
		})
	}

	// Zero time fallback must return a valid preset without panicking.
	spec, local := selectPreset(types.RealmEurope, time.Time{})
	if local.IsZero() || backerImages[spec.key] == nil {
		t.Fatalf("zero-time fallback returned invalid preset=%q local=%v", spec.key, local)
	}
}

func loadStaticTestAssets(t *testing.T) {
	t.Helper()
	repoRoot, err := filepath.Abs("../../../../..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	fs := os.DirFS(repoRoot)
	if err := assets.LoadAssets(fs, "static"); err != nil {
		t.Fatalf("load static assets: %v", err)
	}
	if err := renderv1.InitLoadedAssets(); err != nil {
		t.Fatalf("init renderv1 assets: %v", err)
	}
	if err := common.InitLoadedAssets(); err != nil {
		t.Fatalf("init common assets: %v", err)
	}
	if err := localization.LoadAssets(fs, "static/localization"); err != nil {
		t.Fatalf("load localization: %v", err)
	}
}

func TestBlackboardSessionAndPeriodRender(t *testing.T) {
	loadStaticTestAssets(t)

	cl := statsclient.NewClient(tests.StaticTestingFetch(), tests.StaticTestingDatabase(), nil, language.English)
	ctx := context.Background()
	now := time.Date(2026, 1, 15, 22, 40, 0, 0, time.UTC) // 16:40 CT (Golden Hour)

	sc, sm, err := cl.SessionCards(ctx, tests.DefaultAccountNA, now, statscommon.WithWN8())
	if err != nil {
		t.Fatalf("SessionCards: %v", err)
	}

	// Prepare period cards directly via fetch + periodprep so -race tests our theme cleanly
	// without triggering the pre-existing goroutine err-shadow race in client/v2/period.go:32.
	perStats, err := tests.StaticTestingFetch().CurrentStats(ctx, tests.DefaultAccountNA)
	if err != nil {
		t.Fatalf("CurrentStats: %v", err)
	}
	var vehIDs []string
	for id := range perStats.RegularBattles.Vehicles {
		vehIDs = append(vehIDs, id)
	}
	glossary, err := tests.StaticTestingDatabase().GetVehicles(ctx, vehIDs)
	if err != nil {
		t.Fatalf("GetVehicles: %v", err)
	}
	printer, err := localization.NewPrinterWithFallback("stats", language.English, language.English)
	if err != nil {
		t.Fatalf("NewPrinterWithFallback: %v", err)
	}
	reqOpts := statscommon.RequestOptions{statscommon.WithWN8()}.Options()
	pc, err := periodprep.NewCards(perStats, glossary, reqOpts.PrepareOpts(printer, language.English)...)
	if err != nil {
		t.Fatalf("NewCards: %v", err)
	}

	theme := Theme()

	// 1. Full Session card (1444x926)
	sessImg, err := sessionrender.CardsToImage(sm.Stats["session"], sm.Stats["career"], sc, nil, common.WithTheme(theme))
	if err != nil {
		t.Fatalf("session CardsToImage: %v", err)
	}
	if b := sessImg.Bounds(); b.Dx() != backerWidth || b.Dy() != backerHeight {
		t.Fatalf("session bounds = %dx%d, want %dx%d", b.Dx(), b.Dy(), backerWidth, backerHeight)
	}

	// 2. Right-cropped Career/Period card (740x926)
	perImg, err := periodrender.CardsToImage(perStats, pc, nil, common.WithTheme(theme))
	if err != nil {
		t.Fatalf("period CardsToImage: %v", err)
	}
	if b := perImg.Bounds(); b.Dx() != careerCropX || b.Dy() != backerHeight {
		t.Fatalf("period bounds = %dx%d, want %dx%d", b.Dx(), b.Dy(), careerCropX, backerHeight)
	}

	// 3. Zero-vehicle session auto-crops cleanly to 740x926
	scNoVeh := sc
	scNoVeh.Unrated.Vehicles = nil
	croppedSess, err := sessionrender.CardsToImage(sm.Stats["session"], sm.Stats["career"], scNoVeh, nil, common.WithTheme(theme))
	if err != nil {
		t.Fatalf("0-vehicle session CardsToImage: %v", err)
	}
	if b := croppedSess.Bounds(); b.Dx() != careerCropX || b.Dy() != backerHeight {
		t.Fatalf("0-vehicle session bounds = %dx%d, want %dx%d", b.Dx(), b.Dy(), careerCropX, backerHeight)
	}

	// 4. Concurrency safety check (run with -race)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			s := sm.Stats["session"]
			s.LastBattleTime = now.Add(time.Duration(idx*6) * time.Hour)
			img, err := sessionrender.CardsToImage(s, sm.Stats["career"], sc, nil, common.WithTheme(theme))
			if err != nil || img.Bounds().Dx() != backerWidth {
				t.Errorf("concurrent render %d failed: err=%v", idx, err)
			}
		}(i)
	}
	wg.Wait()
}
