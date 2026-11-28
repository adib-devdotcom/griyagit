FROM ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive \
    GOPATH=/go \
    PATH=/go/bin:/usr/local/go/bin:$PATH

# --- Base deps + Linux GUI deps (webkit2gtk) + Windows cross deps (mingw) + packaging tools
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates curl git build-essential pkg-config \
      libgtk-3-dev libwebkit2gtk-4.1-dev \
      gcc-mingw-w64-x86-64 g++-mingw-w64-x86-64 \
      nsis \
      rpm \
      && rm -rf /var/lib/apt/lists/*

# --- Go toolchain (versi resmi, bukan dari apt yang biasanya tua)
ARG GO_VERSION=1.22.9
RUN curl -fsSL https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz -o /tmp/go.tar.gz \
    && tar -C /usr/local -xzf /tmp/go.tar.gz \
    && rm /tmp/go.tar.gz

# --- Wails CLI + nfpm (buat .deb/.rpm)
RUN go install github.com/wailsapp/wails/v2/cmd/wails@latest \
    && go install github.com/goreleaser/nfpm/v2/cmd/nfpm@latest

WORKDIR /src
ENTRYPOINT ["/src/build/docker/entrypoint.sh"]
