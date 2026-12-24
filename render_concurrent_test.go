package main

import (
	"sync"
	"testing"
	"time"

	common "github.com/cufee/aftermath/internal/stats/client/common"
	client "github.com/cufee/aftermath/internal/stats/client/v2"
	"github.com/cufee/aftermath/tests"
	"github.com/cufee/aftermath/tests/env"
	"github.com/stretchr/testify/assert"
	"golang.org/x/text/language"
)

// Run with -race, renders share fonts, icons and logos
func TestConcurrentRender(t *testing.T) {
	env.LoadTestEnv(t)
	stats := client.NewClient(tests.StaticTestingFetch(), tests.StaticTestingDatabase(), nil, language.English)

	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			_, _, err := stats.PeriodImage(t.Context(), tests.DefaultAccountNA, time.Now(), common.WithWN8())
			assert.NoError(t, err)
		})
		group.Go(func() {
			_, _, err := stats.SessionImage(t.Context(), tests.DefaultAccountNA, time.Now(), common.WithWN8())
			assert.NoError(t, err)
		})
	}
	group.Wait()
}
