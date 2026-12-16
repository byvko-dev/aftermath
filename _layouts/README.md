# Account layout studies

Run from the repository root on macOS with Go, pkg-config, ripgrep and Pango/Cairo installed. Apex and Eclipse use the bot’s prepared cards but compose independent images in Go. Pango shapes the Mac fonts and mixed-script names for these prototypes only. The values below satisfy package initialization without loading real credentials.

```sh
env $(rg --no-filename -o 'MustGetEnv\("[A-Z0-9_]+' internal/constants | cut -d'"' -f2 | sed 's/$/=1/') go run ./_layouts
```

`StaticTestingFetch` randomizes WN8 once per scenario. Compare the two themes from the same run. Names, tiers, dates and order test fit. The 12-tank example reuses two records. Totals include all played vehicles, including those beyond the ten recent rows. The program also renders rating only, one tank selected and no battles.

The PNGs in `.amp/in/` are named by theme, view and scenario. JPEG previews in `.amp/in/artifacts/` use two pixels per display point. They assume available widths of 320, 480 and 600 points and a shared height limit of 350 points.

Append `atlas` to the command for the 32 concepts, or `atlas 19` for just the metro map. The numbered `scene-*.jpg` images use the same five-tank session in a single run. These are fixed compositions for exploring art direction, not responsive layouts. Visual comparisons of WN8 and battle counts use the highest tank value in that session as their reference.
