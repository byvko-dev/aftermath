# Browser-engine stat renderer (prototype)

Renders Aftermath session cards with a pool of warm headless Chromium tabs.
Go builds `session.Cards` from the mock fetch client and database, sends them
as JSON to a preloaded design page (`window.render(payload)`), freezes all
CSS/Web animations at one frame, and captures the card with
`Page.captureScreenshot` (viewport fitted to the card, JPEG/PNG/WebP encoded by
Chromium).

Designs in `web/` (13): `timing` (F1 timing tower), `phantom` (Persona-style
results), `bf` (Battlefield 3/4 round report), `pixel` (Terraria-style pixel
art), `ps2` (PS2 memory card, WebGL2 instanced cubes), `pipboy` (CRT terminal
with SVG barrel distortion), `bento`, `ticker` (stock board with candlesticks),
`receipt`, `glass` (Liquid Glass refraction via SVG filters in
`backdrop-filter`), `holo` (CSS 3D card), `shader` (WebGPU raymarched pillars),
`kinetic` (variable-font poster over WebGL2).

Every page implements one contract through `web/common.js`: `install(draw,
{hero})` registers `window.render(payload)`; the payload carries `view`
(session or career), the prepared cards (1 to 10 tanks) and optionally `width`.
Each stat gets a `ref` to compare against (career in the session view, the
player's average in the career view). A page that sets `window.fluid = true`
reflows to `width`; the engine scales the rest with the device pixel ratio.

    go build -o /tmp/webrender ./experiments/webrender
    experiments/webrender/run.sh -chrome <chrome-headless-shell> -out /tmp/cards   # timings + images
    experiments/webrender/run.sh -chrome <...> -breakdown -n 10                      # capture/encode cost
    experiments/webrender/run.sh -dump   # sample-{s10,s5,s3,s1,c10,c3,c1}.json; open web/<design>.html?sample=c3
    experiments/webrender/run.sh -chrome <...> -layout 640 -width 640           # fluid designs at 640 px

`Dockerfile` + `bench.sh` build a linux/amd64 benchmark for a GPU node
(Mesa RADV / radeonsi); see the bench script for what it runs.
