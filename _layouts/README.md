# Account layout studies

Run from the repository root on macOS with Go, pkg-config, ripgrep and Pango/Cairo installed. The prototype uses system Arial and Pango fallback for shaped text. It stays outside the bot build. The values below satisfy package initialization without loading real credentials.

```sh
mkdir -p .amp/in/artifacts
env $(rg --no-filename -o 'MustGetEnv\("[A-Z0-9_]+' internal/constants | cut -d'"' -f2 | sed 's/$/=1/') go run ./_layouts
```

Each run draws new random WN8 values from `StaticTestingFetch` once per scenario. Compare A and B within that run. The original PNGs go to `.amp/in/`, with session `-0` and career `-1`. JPEG previews in `.amp/in/artifacts/` use two pixels per display point. The phone and tablet widths are assumptions; all three use the same 350-point height cap.
