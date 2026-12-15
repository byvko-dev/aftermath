# Benchmark image for the animated stat card prototype (linux/amd64).
# Build from the repository root:
#   docker buildx build --platform linux/amd64 -f cmd/animated-proto/bench/Dockerfile .
FROM --platform=$BUILDPLATFORM golang:1.27-trixie AS build
RUN dpkg --add-architecture amd64 && apt-get update \
	&& apt-get install -y --no-install-recommends gcc-x86-64-linux-gnu libc6-dev-amd64-cross libwebp-dev:amd64 pkg-config
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=1 GOOS=linux GOARCH=amd64 CC=x86_64-linux-gnu-gcc \
	PKG_CONFIG_LIBDIR=/usr/lib/x86_64-linux-gnu/pkgconfig:/usr/share/pkgconfig
RUN go build -o /out/animated-proto ./cmd/animated-proto \
	&& go build -o /out/baseline ./cmd/animated-proto/baseline \
	&& grep -ohE 'MustGetEnv\("[A-Z_0-9]+"' internal/constants/*.go | sed -E 's/MustGetEnv\("([A-Z_0-9]+)"/\1=1/' | sort -u > /out/proto.env

FROM debian:trixie-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
	libwebp7 ffmpeg mesa-va-drivers vainfo ca-certificates \
	&& rm -rf /var/lib/apt/lists/*
COPY --from=build /out/animated-proto /out/baseline /usr/local/bin/
COPY --from=build /out/proto.env /app/proto.env
COPY static /app/static
COPY cmd/animated-proto/bench/bench.sh /app/bench.sh
ENTRYPOINT ["/app/bench.sh"]
