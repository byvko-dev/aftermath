package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/cufee/aftermath/internal/localization"
	"github.com/cufee/aftermath/internal/render/assets"
	rc "github.com/cufee/aftermath/internal/render/common"
	render "github.com/cufee/aftermath/internal/render/v1"
	common "github.com/cufee/aftermath/internal/stats/client/common"
	client "github.com/cufee/aftermath/internal/stats/client/v2"
	"github.com/cufee/aftermath/tests"
	"golang.org/x/text/language"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	static := os.DirFS(".")
	must(assets.LoadAssets(static, "static"))
	must(render.InitLoadedAssets())
	must(rc.InitLoadedAssets())
	must(localization.LoadAssets(static, "static/localization"))
	c := client.NewClient(tests.StaticTestingFetch(), tests.StaticTestingDatabase(), nil, language.English)
	var times []time.Duration
	var out []byte
	for i := 0; i < 12; i++ {
		start := time.Now()
		img, _, err := c.SessionImage(context.Background(), tests.DefaultAccountNA, time.Now(), common.WithWN8())
		if err != nil {
			panic(err)
		}
		var buf bytes.Buffer
		img.PNG(&buf)
		times = append(times, time.Since(start))
		out = buf.Bytes()
	}
	fmt.Println("first(cold-ish):", times[0])
	t := times[2:]
	sort.Slice(t, func(a, b int) bool { return t[a] < t[b] })
	fmt.Println("p50:", t[len(t)/2], "max:", t[len(t)-1], "bytes:", len(out))
	os.WriteFile(os.Args[1]+"/baseline.png", out, 0o644)
	cards, _, _ := c.SessionCards(context.Background(), tests.DefaultAccountNA, time.Now(), common.WithWN8())
	j, _ := json.MarshalIndent(cards, "", " ")
	os.WriteFile(os.Args[1]+"/cards.json", j, 0o644)
}
