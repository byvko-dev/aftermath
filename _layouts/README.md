# Account layout studies

Run from the repository root on macOS with Go, pkg-config, ripgrep and Pango/Cairo installed. Apex and Eclipse use the bot’s prepared cards but compose independent images in Go. Pango shapes the Mac fonts and mixed-script names for these prototypes only. The values below satisfy package initialization without loading real credentials.

```sh
env $(rg --no-filename -o 'MustGetEnv\("[A-Z0-9_]+' internal/constants | cut -d'"' -f2 | sed 's/$/=1/') go run ./_layouts
```

`StaticTestingFetch` randomizes WN8 once per scenario. Compare the two themes from the same run. Names, tiers, dates and order test fit. The 12-tank example reuses two records. Totals include all played vehicles, including those beyond the ten recent rows. The program also renders rating only, one tank selected and no battles.

The PNGs in `.amp/in/` are named by theme, view and scenario. JPEG previews in `.amp/in/artifacts/` use two pixels per display point. They assume available widths of 320, 480 and 600 points and a shared height limit of 350 points.

Append `atlas` to the command for the concept collection, or `atlas 19` for just the metro map. The numbered `study-*.jpg` images use the same five-tank session in a single run. These are fixed compositions for exploring art direction, not responsive layouts.

Append `metro` instead for three responsive maps of the same prepared cards:

- Confluence gives each tank a branch. Its hue is the WN8 band and its width follows battles relative to the busiest tank, with a minimum stroke for visibility. Gold rings mark awards. Missing WN8 leaves the station disconnected. Career shows only the qualifying highlights.
- Express stops at recent tanks in red and award winners in gold. A double station belongs to both. Short or long lists switch from stacked station labels to full-width rows.
- Links follows each award from the metric that earned it: WN8 in blue, battles in orange and damage in red. An award the bot suppresses gets no track.

The separate teal line groups rating results. Small up/down triangles compare session values with their saved baselines, independently of line color. Only the English caption set is exercised here.
