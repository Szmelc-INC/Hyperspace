# Maintainer: SilverX (Szmelc.INC) <serainox@gmail.com>
pkgname=hyperspace-git
_pkgname=hyperspace
pkgver=0.2.0
pkgrel=1
pkgdesc="All-in-one Hyprland environment: modular Lua config plus a TUI/CLI for binds, settings, themes, wallpapers, notifications, profiles and sessions"
arch=('x86_64' 'aarch64')
url="https://github.com/Szmelc-INC/Hyperspace"
license=('MIT')
depends=('diffutils' 'tar' 'procps-ng')
makedepends=('git' 'go' 'make')
checkdepends=('python' 'lua')
optdepends=(
  'hyprland>=0.57: compositor (Lua config); also verifies every config change'
  'hyprpaper: wallpaper daemon (images, slideshows)'
  'mpvpaper: video and gif wallpapers'
  'ffmpeg: video thumbnails in the wallpaper picker'
  'yt-dlp: wallpapers from YouTube and gif pages (wall add/set <url>)'
  'zenity: file chooser for "Add files…" in the wallpaper menu'
  'matugen: themes generated from images'
  'hyprlock: lock screen'
  'waybar: status bar'
  'dunst: notifications'
  'rofi: launcher and menus'
  'wlogout: logout menu'
  'fuzzel: launcher used by clip'
  'kitty: terminal (themed config and kittens)'
  'tmux: terminal multiplexer (themed status line)'
  'mpv: video player (themed OSD/OSC)'
  'thunar: file manager (GTK 3 colors, custom actions)'
  'featherpad: editor (syntax colors)'
  'qt6ct: Qt 6 colors for FeatherPad and other Qt apps'
  'btop: system monitor (theme)'
  'cava: audio visualizer (theme)'
  'cliphist: clipboard history for clip'
  'wl-clipboard: clipboard tools'
  'grim: screenshots'
  'slurp: region selection'
  'playerctl: media keys'
  'brightnessctl: brightness keys'
  'jq: JSON in bind scripts'
  'libnotify: notify-send'
  'polkit: pkexec for installing packages from the TUI'
  'paru: AUR packages (or yay)'
)
provides=("$_pkgname")
conflicts=("$_pkgname")
source=("$_pkgname::git+$url.git")
sha256sums=('SKIP')

pkgver() {
  cd "$_pkgname"
  printf '%s.r%s.g%s' "$(sed -n 's/^var Version = "\(.*\)"/\1/p' internal/core/env.go)" \
    "$(git rev-list --count HEAD)" "$(git rev-parse --short HEAD)"
}

build() {
  cd "$_pkgname"
  export CGO_ENABLED=0 GOFLAGS="-buildmode=pie -trimpath -mod=readonly -modcacherw"
  make build
}

check() {
  cd "$_pkgname"
  export CGO_ENABLED=0 GOFLAGS="-mod=readonly -modcacherw"
  go test ./...
  make test-equiv
  tests/smoke.sh
}

package() {
  cd "$_pkgname"
  make DESTDIR="$pkgdir" PREFIX=/usr install
}
