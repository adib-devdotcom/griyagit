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
      patchelf desktop-file-utils \
      && rm -rf /var/lib/apt/lists/*

# Layer terpisah biar kalau nambah paket kecil lagi nanti gak perlu re-download
# mingw dkk yang berat di layer apt-get utama di atas.
RUN apt-get update && apt-get install -y --no-install-recommends file \
      && rm -rf /var/lib/apt/lists/*

# --- Go toolchain (versi resmi, bukan dari apt yang biasanya tua)
ARG GO_VERSION=1.22.9
RUN curl -fsSL https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz -o /tmp/go.tar.gz \
    && tar -C /usr/local -xzf /tmp/go.tar.gz \
    && rm /tmp/go.tar.gz

# --- Wails CLI + nfpm (buat .deb/.rpm/archlinux)
RUN go install github.com/wailsapp/wails/v2/cmd/wails@latest \
    && go install github.com/goreleaser/nfpm/v2/cmd/nfpm@latest

# --- AppImage tooling: linuxdeploy + gtk plugin + appimagetool.
# AppImage biasanya jalan dengan mount FUSE, tapi Docker build gak punya
# /dev/fuse — jadi tiap AppImage di-extract SEKALI di sini (--appimage-extract)
# dan dipanggil langsung lewat AppRun hasil extract-nya, gak perlu FUSE lagi
# pas dipakai di entrypoint.sh.
RUN curl -fsSL -o /tmp/linuxdeploy.AppImage \
      https://github.com/linuxdeploy/linuxdeploy/releases/download/continuous/linuxdeploy-x86_64.AppImage \
    && chmod +x /tmp/linuxdeploy.AppImage \
    && cd /tmp && ./linuxdeploy.AppImage --appimage-extract >/dev/null \
    && mv squashfs-root /opt/linuxdeploy \
    && ln -s /opt/linuxdeploy/AppRun /usr/local/bin/linuxdeploy \
    && rm -f /tmp/linuxdeploy.AppImage

RUN curl -fsSL -o /usr/local/bin/linuxdeploy-plugin-gtk.sh \
      https://raw.githubusercontent.com/linuxdeploy/linuxdeploy-plugin-gtk/master/linuxdeploy-plugin-gtk.sh \
    && chmod +x /usr/local/bin/linuxdeploy-plugin-gtk.sh

RUN curl -fsSL -o /tmp/appimagetool.AppImage \
      https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage \
    && chmod +x /tmp/appimagetool.AppImage \
    && cd /tmp && ./appimagetool.AppImage --appimage-extract >/dev/null \
    && mv squashfs-root /opt/appimagetool \
    && ln -s /opt/appimagetool/AppRun /usr/local/bin/appimagetool \
    && rm -f /tmp/appimagetool.AppImage

WORKDIR /src
ENTRYPOINT ["/src/build/docker/entrypoint.sh"]
