# Account layout studies

Run from the repository root on macOS with Go, pkg-config, ripgrep and Pango/Cairo installed. Apex and Eclipse use the bot’s prepared cards but compose independent images in Go. Pango shapes the Mac fonts and mixed-script names for these prototypes only. The values below satisfy package initialization without loading real credentials.

```sh
env $(rg --no-filename -o 'MustGetEnv\("[A-Z0-9_]+' internal/constants | cut -d'"' -f2 | sed 's/$/=1/') go run ./_layouts
```

`StaticTestingFetch` randomizes WN8 once per scenario. Compare the two themes from the same run. Names, tiers, dates and order test fit. The 12-tank example reuses two records. Totals include all played vehicles, including those beyond the ten recent rows. The program also renders rating only, one tank selected and no battles.

The PNGs in `.amp/in/` are named by theme, view and scenario. JPEG previews in `.amp/in/artifacts/` use two pixels per display point. They assume available widths of 320, 480 and 600 points and a shared height limit of 350 points.

Append `atlas` to the command for the concept collection, or `atlas 19` for just the metro map. The numbered `study-*.jpg` images use the same five-tank session in a single run. These are fixed compositions for exploring art direction, not responsive layouts.

Append `metro` for maps with and without the rating strip. The 1–10 vehicle series replays the mock WN8 samples from the ten-vehicle reference so the maps show the same scores on every run. The prototypes use English captions.

The red and green tracks enter from the left and turn down. Session compares each vehicle with its own career, newest first. Career compares each vehicle with the account, most battles first. Compact shows only career highlights. The WN8 ring sits on red for below, green for above, or between tracks for a tie or missing comparison. The comparison uses the first difference in WN8, average damage, then win rate.

- `junction` joins all three lines in one diagonal station. The ring on the blue route shows the overall WN8 band. Stops below win rate and damage use green for above career, red for below, and blue for a tie or no comparison. The two direction markers repeat below the last vehicle.
- Crossrail follows recent tanks in red. A red center marks Biggest Impact. Green continues from damage to Best Performance and gold from battles to Favorite Tank. If an award is absent, that route ends at the overview. The reordered five-tank fixture moves the Lorraine to the newest position to exercise the reverse bend.
