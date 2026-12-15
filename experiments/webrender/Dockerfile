# Benchmark image for the browser-engine renderer on an AMD (Mesa) GPU node.
# Build context: the aftermath repo root, after
#   GOOS=linux GOARCH=<arch> CGO_ENABLED=0 go build -o experiments/webrender/webrender-linux-<arch> ./experiments/webrender
FROM debian:trixie-slim
ARG TARGETARCH
RUN apt-get update && apt-get install -y --no-install-recommends \
      chromium-headless-shell procps fonts-liberation \
      mesa-vulkan-drivers libvulkan1 vulkan-tools libgl1-mesa-dri libegl1 libgles2 libgbm1 \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY static/fonts static/fonts
COPY static/images static/images
COPY static/localization static/localization
COPY experiments/webrender/web experiments/webrender/web
COPY experiments/webrender/proto.env experiments/webrender/bench.sh ./
COPY experiments/webrender/webrender-linux-${TARGETARCH} /app/webrender
ENV CHROME_BIN=/usr/lib/chromium/chromium-headless-shell
ENTRYPOINT ["/app/bench.sh"]
