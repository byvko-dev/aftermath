# Account layout studies

Run from the repository root on macOS with Go, pkg-config, ripgrep and Pango/Cairo installed. Apex and Eclipse use the bot’s prepared cards but compose independent images in Go. Pango shapes the Mac fonts and mixed-script names for these prototypes only. The values below satisfy package initialization without loading real credentials.

```sh
env $(rg --no-filename -o 'MustGetEnv\("[A-Z0-9_]+' internal/constants | cut -d'"' -f2 | sed 's/$/=1/') go run ./_layouts
```

`StaticTestingFetch` randomizes WN8 once per scenario. Compare the two themes from the same run. Names, tiers, dates and order test fit. The 12-tank example reuses two records. Totals include all played vehicles, including those beyond the ten recent rows. The program also renders rating only, one tank selected and no battles.

The PNGs in `.amp/in/` are named by theme, view and scenario. JPEG previews in `.amp/in/artifacts/` use two pixels per display point. They assume available widths of 320, 480 and 600 points and a shared height limit of 350 points.

Append `atlas` to the command for the concept collection, or `atlas 19` for just the metro map. The numbered `study-*.jpg` images use the same five-tank session in a single run. These are fixed compositions for exploring art direction, not responsive layouts.

Append `metro` for maps of the same prepared cards, including regular-only runs with 1, 5, 8, 10 and 12 tanks. Every route uses the same stroke. Chevrons point above or below the player’s own career value. On WN8, the chevron’s color shows the performance band. An underline carries the band alone when there’s no direction to show. The prototypes use English captions.

- Crossrail follows recent tanks in red. A red center marks Biggest Impact. Green continues from damage to Best Performance and gold from battles to Favorite Tank. If an award is absent, that route ends at the overview. The reordered five-tank fixture moves the Lorraine to the newest position to exercise the reverse bend.
- Circle’s red line enters from the top (`turn`) or the left (`open`) and leaves on the left. Blue serves all recent tanks, gold serves highlights, and a double stop belongs to both. Career, fewer than four tanks and winners outside the recent list use only these two variants.
