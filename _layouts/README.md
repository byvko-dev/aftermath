# Account layout studies

Run from the repository root on macOS with Go, pkg-config, ripgrep and Pango/Cairo installed. Apex and Eclipse use the bot’s prepared cards but compose independent images in Go. Pango shapes the Mac fonts and mixed-script names for these prototypes only. The values below satisfy package initialization without loading real credentials.

```sh
env $(rg --no-filename -o 'MustGetEnv\("[A-Z0-9_]+' internal/constants | cut -d'"' -f2 | sed 's/$/=1/') go run ./_layouts
```

`StaticTestingFetch` randomizes WN8 once per scenario. Compare the two themes from the same run. Names, tiers, dates and order test fit. The 12-tank example reuses two records. Totals include all played vehicles, including those beyond the ten recent rows. The program also renders rating only, one tank selected and no battles.

The PNGs in `.amp/in/` are named by theme, view and scenario. JPEG previews in `.amp/in/artifacts/` use two pixels per display point. They assume available widths of 320, 480 and 600 points and a shared height limit of 350 points.

Append `atlas` to the command for the concept collection, or `atlas 19` for just the metro map. The numbered `study-*.jpg` images use the same five-tank session in a single run. These are fixed compositions for exploring art direction, not responsive layouts.

Append `metro` for maps with and without a ranked ticket. The 1–10 vehicle series replays the mock WN8 samples from the ten-vehicle reference so the maps show the same scores on every run. The prototypes use English captions.

Append `services` for session and career maps from three mock accounts, the WN8 and rank key, and comparisons of route colors and station treatments. One comparison track stays solid. The other determines the backer and ticket: twin rails for a tram, dashes for a ferry, or an inset stripe of dashes for an express. Rank colors the emblem and caption. A rating-only report prints just the ticket under the header.

The backers are simplified transit diagrams drawn in Go: the Croydon loop and branches on [London Trams](https://content.tfl.gov.uk/tram-service-map.pdf), the fan of [Sydney ferries](https://transportnsw.info/document/8943/Sydney-ferries-network-map.pdf) at Circular Quay, and the Airport Express corridor on the [Hong Kong MTR](https://www.mtr.com.hk/archive/en/services/routemap.pdf). The account ID seeds the line patterns, crop and zoom.

The backer zoom keeps its strokes at 80–90% of the foreground width. Ticket placement, paper crop, curl and occasional tears use the account ID and the sum of regular and rating battles before filtering. A refresh keeps the ticket identical. `next-ticket` advances just the battle count seed by one for comparison. Wider cards use a shallower angle to keep the corners inside the margin.

The paper scan lightly shades the stock before printing. Its strongest vertical crease sets the bend in the finished ticket, so the print and cut edges move together. One end lifts off the map. The shadow stays on the map, and only one in four tickets gets a tear.

`paper/folds.jpg` combines rotated, contrast-adjusted grayscale scans of Creases, Crinkled Dark Paper 1 and 2, and Jcard Creases Back from [Fynaven’s Texture Pack 1 – Papers](https://cc0.fynaven.com/packs/texture-pack-1-papers) ([CC0](https://creativecommons.org/publicdomain/zero/1.0/)). `paper/tears.png` contains two cropped, masked and contrast-adjusted details from [Torn Ripped Wrinkled Damaged Paper Free High Resolution Texture Creative Commons](https://commons.wikimedia.org/wiki/File:Torn_Ripped_Wrinkled_Damaged_Paper_Free_High_Resolution_Texture_Creative_Commons_(8077074905).jpg) by D Sharon Pruitt ([CC BY 2.0](https://creativecommons.org/licenses/by/2.0/)). Include that credit with shared renders.

The red and green tracks enter from the left and turn down. Session compares each vehicle with its own career, newest first. Career compares each vehicle with the account, most battles first. Compact shows only career highlights. The WN8 ring sits on red for below, green for above, or between tracks for a tie or missing comparison. The comparison uses the first difference in WN8, average damage, then win rate.

- `junction` links three platforms. The stop beside the score shows the overall WN8 band. Stops below win rate and damage use green for above career, red for below, and the overview color for a tie or no comparison. The sign to the right of each vehicle name shows its tier. WN8 sits next to the station, followed by win rate, average damage and battles. The `numbers` variant moves the band color from the ring to the WN8 figure.
- Crossrail follows recent tanks in red. A red center marks Biggest Impact. Green continues from damage to Best Performance and gold from battles to Favorite Tank. If an award is absent, that route ends at the overview. The reordered five-tank fixture moves the Lorraine to the newest position to exercise the reverse bend.

The palette comparisons use [TfL’s Central, District and Victoria RGB values](https://content.tfl.gov.uk/tfl-colour-standard.pdf), [MTA’s subway red, dark green and blue](https://www.mta.info/document/168976), and strokes sampled from the [Hong Kong MTR map](https://www.mtr.com.hk/archive/en/services/routemap.pdf). The default combines MTA red, a lighter District green and slate. `plum` and `island` change only the overview route. The [Sydney ferry map](https://transportnsw.info/document/8943/Sydney-ferries-network-map.pdf) supplied the water tint for the boarding pass. WN8 and tier swatches use Aftermath’s existing bands.
