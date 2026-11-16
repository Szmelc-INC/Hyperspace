# Maintainer: SilverX (Szmelc.INC) <serainox@gmail.com>
pkgname=hyperspace-git
_pkgname=hyperspace
pkgver=0.1.0
pkgrel=1
pkgdesc="All-in-one Hyprland environment: configs (hyprland, waybar, dunst, rofi, hyprpaper, hyprlock, wlogout, fuzzel) and tools"
arch=('any')
url="https://github.com/sernik77/hyperspace"
license=('MIT')
depends=('bash' 'coreutils' 'diffutils' 'findutils' 'grep' 'sed')
makedepends=('git' 'make')
optdepends=(
  'hyprland>=0.57: compositor (Lua config)'
  'hyprpaper: wallpaper daemon'
  'hyprlock: lock screen'
  'waybar: status bar'
  'dunst: notifications'
  'rofi: launcher and menus'
  'wlogout: logout menu'
  'fuzzel: launcher used by clip'
  'cliphist: clipboard history for clip'
  'wl-clipboard: clipboard tools'
  'grim: screenshots'
  'slurp: region selection'
  'playerctl: media keys'
  'brightnessctl: brightness keys'
  'jq: JSON in scripts'
  'libnotify: notify-send'
)
provides=("$_pkgname")
conflicts=("$_pkgname")
source=("$_pkgname::git+$url.git")
sha256sums=('SKIP')

pkgver() {
  cd "$_pkgname"
  printf '%s.r%s.g%s' "$(sed -n 's/^VERSION="\(.*\)"/\1/p' bin/hyperspace)" \
    "$(git rev-list --count HEAD)" "$(git rev-parse --short HEAD)"
}

check() {
  cd "$_pkgname"
  bash -n bin/hyperspace
  tests/smoke.sh
}

package() {
  cd "$_pkgname"
  make DESTDIR="$pkgdir" PREFIX=/usr install
}
