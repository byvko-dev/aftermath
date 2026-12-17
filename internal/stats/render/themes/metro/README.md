# Metro

`/theme select` selects Metro for session and career images. The renderer uses Go and embedded assets. It needs no system fonts, network access, browser or CGO. Run `go test -run TestRenderMetro .` with the usual test environment to render both views. `go test -bench Session10 -benchmem ./internal/stats/render/themes/metro` measures the warm ten-vehicle session including PNG encoding, excluding data fetch and card preparation.

## Reading the map

Session orders vehicles by most recent battle and compares each with its own pre-session record. Career orders by battle count and compares each with the account. Up to ten vehicles appear, including the highlighted vehicles. When more than ten qualify, the header shows the displayed and total counts.

Rating-only views put the numbers directly on one route. The first station carries the service emblem in the rank color. With no battles in the selected period or filter, a single neutral stop sits on a wider view of the account's network. Missing snapshots and request failures still go through the bot's error handling.

A station on green means above baseline, red means below. Use the first difference in WN8, average damage, then win rate. A tie or missing comparison spans both tracks. The ring represents the WN8 band independently of the track. The rating emblem represents rank.

Account ID seeds the routes, backer and ticket type. The ticket uses a separate random stream seeded by account ID and total battles. Keep the map and ticket streams separate so a change in ticket wear cannot move the routes.

## Backer atlas

The 145 backers are schematic excerpts, not current service maps. The account ID picks a sheet independently of the player's server. The colors belong to the network on that sheet. The stats always use the same comparison and WN8 colors.

`atlas.go` holds 142 sheets. Each line lists a color and consecutive station coordinates. Place one interchange at (0, 0) for the crop, use horizontal, vertical or 45° segments, and reuse an exact coordinate for a transfer. The renderer rounds bends, omits minor stops on corners and tints the local colors against the paper. The other three sheets in `backer.go` have custom loops, parallel tracks and linked stops.

## Asset sources

- 138 sheets use [Wikidata structured data](https://www.wikidata.org/wiki/Wikidata:Licensing) (CC0). The Q numbers beside the routes identify the lines. The offline selection followed adjacent stations (P197) on a common line (P81) with a color (P465), starting from metro stations (Q928830 and subclasses). Coordinates (P625) guided the headings on a 58-unit grid. The diagrams simplify branches and distances, and the data can include proposed or historic service.
- Four hand-drawn excerpts use the shared corridor on [Addis Ababa Light Rail](https://en.wikipedia.org/wiki/Addis_Ababa_Light_Rail), the [Gautrain](https://bombelacontent.s3.eu-west-1.amazonaws.com/travelrules/Gautrain_User_Guide_FA_2022.pdf) airport branch, [Auckland](https://at.govt.nz/media/1977420/pt-information-guide.pdf) before City Rail Link and the [Melbourne City Loop](https://www.metrotrains.com.au/maps/).
- The original schematic backers follow the Croydon loop on [London Trams](https://content.tfl.gov.uk/tram-service-map.pdf), Circular Quay on [Sydney Ferries](https://transportnsw.info/document/8943/Sydney-ferries-network-map.pdf) and the Airport Express on the [Hong Kong MTR](https://www.mtr.com.hk/archive/en/services/routemap.pdf).
- `paper/folds.jpg` combines grayscale crops of Creases, Crinkled Dark Paper 1 and 2, and Jcard Creases Back from [Fynaven’s Texture Pack 1: Papers](https://cc0.fynaven.com/packs/texture-pack-1-papers) ([CC0](https://creativecommons.org/publicdomain/zero/1.0/)). `paper/tears.png` uses two original cut masks textured with the same scans.
- Static instances from Google Fonts: [Roboto](https://github.com/google/fonts/tree/main/ofl/roboto) at weight/width 530/90, 690/90 and 900/100. The fallback subsets use weight 650 from [Noto Sans SC](https://github.com/google/fonts/tree/main/ofl/notosanssc), [Noto Sans KR](https://github.com/google/fonts/tree/main/ofl/notosanskr) and [Noto Sans Arabic](https://github.com/google/fonts/tree/main/ofl/notosansarabic). The SIL Open Font License notices in `fonts/` ship with the fonts. SC and KR share a notice.
