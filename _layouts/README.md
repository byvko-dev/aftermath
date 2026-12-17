# Account layout studies

Run from the repository root on macOS with Go, pkg-config, ripgrep and Pango/Cairo installed. Apex and Eclipse use the bot’s prepared cards but compose independent images in Go. Pango shapes the Mac fonts and mixed-script names for these prototypes only. The values below satisfy package initialization without loading real credentials.

```sh
env $(rg --no-filename -o 'MustGetEnv\("[A-Z0-9_]+' internal/constants | cut -d'"' -f2 | sed 's/$/=1/') go run ./_layouts
```

`StaticTestingFetch` randomizes WN8 once per scenario. Compare the two themes from the same run. Names, tiers, dates and order test fit. The 12-tank example reuses two records. Totals include all played vehicles, including those beyond the ten recent rows. The program also renders rating only, one tank selected and no battles.

The PNGs in `.amp/in/` are named by theme, view and scenario. JPEG previews in `.amp/in/artifacts/` use two pixels per display point. They assume available widths of 320, 480 and 600 points and a shared height limit of 350 points.

Append `atlas` to the command for the concept collection, or `atlas 19` for just the metro map. The numbered `study-*.jpg` images use the same five-tank session in a single run. These are fixed compositions for exploring art direction, not responsive layouts.

Append `metro` for maps with and without a ranked ticket. The 1–10 vehicle series replays the mock WN8 samples from the ten-vehicle reference so the maps show the same scores on every run. The prototypes use English captions.

Append `services` for session and career maps from three mock accounts, the WN8 and rank key, and comparisons of route colors, signs and background lines. The account ID seeds the line patterns and background geometry. One comparison track stays solid. The other determines the ticket: twin rails for a tram, dashes for a ferry, or an inset stripe of dashes for an express. Rank colors the emblem and caption. A rating-only report prints just the ticket under the header.

The red and green tracks enter from the left and turn down. Session compares each vehicle with its own career, newest first. Career compares each vehicle with the account, most battles first. Compact shows only career highlights. The WN8 ring sits on red for below, green for above, or between tracks for a tie or missing comparison. The comparison uses the first difference in WN8, average damage, then win rate.

- `junction` joins the routes at a hollow interchange. The blue stop beside the score shows the overall WN8 band. Stops below win rate and damage use green for above career, red for below, and blue for a tie or no comparison. The numbered sign to the right of a vehicle name shows its tier.
- Crossrail follows recent tanks in red. A red center marks Biggest Impact. Green continues from damage to Best Performance and gold from battles to Favorite Tank. If an award is absent, that route ends at the overview. The reordered five-tank fixture moves the Lorraine to the newest position to exercise the reverse bend.

The palette comparisons use [TfL’s Central, District and Victoria RGB values](https://content.tfl.gov.uk/tfl-colour-standard.pdf), [MTA’s subway red, dark green and blue](https://www.mta.info/document/168976), and strokes sampled from the [Hong Kong MTR map](https://www.mtr.com.hk/archive/en/services/routemap.pdf). The default combines MTA red, a lighter District green and MTR’s Island blue. The [Sydney ferry map](https://transportnsw.info/document/8943/Sydney-ferries-network-map.pdf) supplied the water tint for the boarding pass. WN8 and tier swatches use Aftermath’s existing bands.
