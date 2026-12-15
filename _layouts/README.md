# Account layout studies

Run from the repository root on macOS with Go, pkg-config, ripgrep and Pango/Cairo installed. This study calls the session and career renderers directly. Both samples use the usual fonts, with Pango fallback for mixed-script names missing from Roboto. This fallback lives outside the bot build. The values below satisfy package initialization without loading real credentials.

```sh
env $(rg --no-filename -o 'MustGetEnv\("[A-Z0-9_]+' internal/constants | cut -d'"' -f2 | sed 's/$/=1/') sh -c 'go generate ./internal/assets && go run ./_layouts'
```

Each run draws new random WN8 values from `StaticTestingFetch` once per scenario and checks that the original and Dusk renders have identical dimensions. The PNGs in `.amp/in/` are named by theme, view and number of regular tanks played. Both show up to eight recent tanks. Dusk adds the visible count to the footer when the list overflows. JPEG previews in `.amp/in/artifacts/` use two pixels per display point. The phone and tablet widths are assumptions; all three use the same 350-point height cap.
