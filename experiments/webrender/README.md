# Browser-engine stat renderer (prototype)

Renders Aftermath session cards with a pool of warm headless Chromium tabs.
Go builds `session.Cards` from the mock fetch client and database, sends them
as JSON to a preloaded design page (`window.render(payload)`), freezes all
CSS/Web animations at one frame, and captures the card with
`Page.captureScreenshot` (viewport fitted to the card, JPEG/PNG/WebP encoded by
Chromium).

Designs in `web/`: `timing` (F1 timing tower), `phantom` (Persona-style
results), `glass` (Liquid Glass refraction via SVG filters in
`backdrop-filter`), `holo` (CSS 3D holographic card), `shader` (WebGPU
raymarched 3D pillars), `kinetic` (variable-font poster over a WebGL2
liquid-chrome shader).

    go build -o /tmp/webrender ./experiments/webrender
    experiments/webrender/run.sh -chrome <chrome-headless-shell> -out /tmp/cards   # timings + images
    experiments/webrender/run.sh -chrome <...> -breakdown -n 10                      # capture/encode cost
    experiments/webrender/run.sh -dump   # sample-*.json; then open web/<design>.html?sample=full

`Dockerfile` + `bench.sh` build a linux/amd64 benchmark for a GPU node
(Mesa RADV / radeonsi); see the bench script for what it runs.
