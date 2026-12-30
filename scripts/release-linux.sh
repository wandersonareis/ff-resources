#!/usr/bin/env bash
# Build dos apps para Linux (portable) no WSL/Linux — etapa Linux do release.
#
# O que faz:
#   1. Instala o necessário para build (apt: gcc/pkg-config/GTK4/WebKitGTK 6.0;
#      Go >= go.mod; Bun; wails3 na versão pinada do go.mod), se faltar.
#   2. Builda ffx/ff13/launcher para Linux (binários em apps/<app>/bin/).
#   3. Monta os artefatos do release Linux em dist/release-linux/<train>-linux-<arch>/:
#        <asset>-<train>-portable-linux-<arch>.zip   (só FFX/FF13; o launcher não sai solto)
#        ff-resources-suite-linux-<arch>.zip         (launcher + apps + manifest Linux)
#        SHA256SUMS, README-LINUX.txt
#   4. Smoke test: tenta executar o launcher montado (timeout; GUI viva = ok).
#
# O que NÃO faz: publicar release. Sem `gh`, sem tag, sem mexer em VERSION.
# A publicação continua sendo do lado Windows (scripts/release.ps1), que deve
# anexar estes zips ao release do train (ver docs/release.md).
#
# Uso (dentro do WSL, a partir da raiz do repo):
#   bash scripts/release-linux.sh                    # arch do host, todos os apps
#   bash scripts/release-linux.sh --arch=arm64       # cross arm64 via -tags purego (experimental)
#   bash scripts/release-linux.sh --apps=ff13        # só um app (sem suíte)
#   bash scripts/release-linux.sh --skip-install --skip-package --skip-smoke
#
# Notas:
#   - Builda com a stack padrão do Wails v3.1: GTK4 + WebKitGTK 6.0 (o legado
#     -tags gtk3 foi removido na v3.1). Alvo mínimo: Ubuntu 24.04+/Debian 13+.
#     Para não linkar glibc mais nova que o alvo, rode numa distro WSL 24.04.
#   - Se o repo estiver em /mnt/<drive> (drvfs), o script sincroniza uma cópia
#     para $HOME/ff-resources-linux-build (filesystem Linux) e copia os
#     artefatos de volta para <repo>/dist/release-linux/. Rode de novo quantas
#     vezes quiser: nada é apagado, os artefatos ficam para inspeção.
set -euo pipefail

# ---------------------------------------------------------------- args/estado
TARGET_ARCH=""
APPS_CSV="ffx,ff13,launcher"
SKIP_INSTALL=0; SKIP_PACKAGE=0; SKIP_SMOKE=0
for arg in "$@"; do
  case "$arg" in
    --arch=*) TARGET_ARCH="${arg#--arch=}" ;;
    --apps=*) APPS_CSV="${arg#--apps=}" ;;
    --skip-install) SKIP_INSTALL=1 ;;
    --skip-package) SKIP_PACKAGE=1 ;;
    --skip-smoke) SKIP_SMOKE=1 ;;
    -h|--help) grep '^#' "$0" | head -30; exit 0 ;;
    *) echo "arg desconhecido: $arg (use --arch= --apps= --skip-install --skip-package --skip-smoke)" >&2; exit 2 ;;
  esac
done

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export DEBIAN_FRONTEND=noninteractive

info() { printf '\n==> %s\n' "$*"; }
die()  { printf 'ERRO: %s\n' "$*" >&2; exit 1; }

[ "$(uname -s)" = "Linux" ] || die "este script roda em Linux/WSL (uname=$(uname -s)). No Windows, use task build/release do Taskfile raiz."

case "$(uname -m)" in
  x86_64)  HOST_ARCH=amd64 ;;
  aarch64) HOST_ARCH=arm64 ;;
  *) die "arquitetura do host não suportada: $(uname -m)" ;;
esac
TARGET_ARCH="${TARGET_ARCH:-$HOST_ARCH}"
CROSS=0
if [ "$TARGET_ARCH" != "$HOST_ARCH" ]; then
  # Cross p/ arm64 a partir de x86_64 só via purego (CGO cross exigiria Docker).
  { [ "$HOST_ARCH" = amd64 ] && [ "$TARGET_ARCH" = arm64 ]; } \
    || die "cross não suportado: host=$HOST_ARCH alvo=$TARGET_ARCH (suportado: amd64->arm64 via purego)"
  CROSS=1
fi
unset CGO_ENABLED  # CGO_ENABLED=1 vazado do shell quebra o build purego

bin_name() { case "$1" in ffx) echo spira ;; ff13) echo pulse ;; launcher) echo launcher ;; *) return 1 ;; esac; }
IFS=',' read -ra APPS <<< "$APPS_CSV"

# ------------------------------------------------------------ dependências
ver_ge() { # ver_ge ATUAL MINIMO
  [ "$(printf '%s\n%s\n' "$2" "$1" | sort -V | head -n1)" = "$2" ]
}
have() { command -v "$1" >/dev/null 2>&1; }

SUDO=""
if [ "$SKIP_INSTALL" -eq 0 ]; then
  if [ "$(id -u)" -ne 0 ]; then
    if sudo -n true 2>/dev/null; then SUDO="sudo"; else
      die "sem root e sem sudo sem senha: rode como root (wsl -u root) ou instale manualmente (ver cabeçalho), ou use --skip-install"
    fi
  fi
  if have apt-get; then
    info "apt: build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev (+ zip/rsync/curl/git)"
    $SUDO apt-get update -qq
    $SUDO apt-get install -y -qq build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev \
      curl git ca-certificates xz-utils zip unzip rsync > /tmp/ff-apt.log 2>&1 \
      || { tail -20 /tmp/ff-apt.log; die "apt-get install falhou"; }
  else
    info "apt-get não encontrado — pulando etapa apt (instale gcc + GTK4/WebKitGTK 6.0 dev da sua distro)"
  fi
fi

# PATH enxuto (o PATH herdado do Windows traz shims inúteis no Linux)
GO_PREFIX="/usr/local/go"
if [ "$(id -u)" -ne 0 ] && [ ! -w /usr/local ]; then GO_PREFIX="$HOME/.local/go"; fi
export PATH="$GO_PREFIX/bin:$HOME/go/bin:$HOME/.bun/bin:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"

GO_REQ="$(awk '/^go /{print $2}' "$ROOT/go.mod")"
if ! have go || ! ver_ge "$(go version | awk '{print $3}' | sed 's/^go//')" "$GO_REQ"; then
  [ "$SKIP_INSTALL" -eq 1 ] && die "go >= $GO_REQ não encontrado e --skip-install dado"
  GO_DL="${GO_VERSION:-1.27.4}"
  ver_ge "$GO_DL" "$GO_REQ" || GO_DL="$GO_REQ"
  GO_TARBALL_ARCH="$(uname -m)"
  info "instalando Go $GO_DL em $GO_PREFIX"
  curl -fsSL "https://go.dev/dl/go${GO_DL}.linux-${GO_TARBALL_ARCH}.tar.gz" -o /tmp/ff-go.tgz
  $SUDO rm -rf "$GO_PREFIX"; $SUDO mkdir -p "$(dirname "$GO_PREFIX")"
  $SUDO tar -C "$(dirname "$GO_PREFIX")" -xzf /tmp/ff-go.tgz
fi
info "go: $(go version)"

if ! have bun; then
  [ "$SKIP_INSTALL" -eq 1 ] && die "bun não encontrado e --skip-install dado"
  info "instalando Bun"
  curl -fsSL https://bun.sh/install | bash >/dev/null
  export PATH="$HOME/.bun/bin:$PATH"
fi
info "bun: $(bun --version)"

WAILS_PIN="$(awk '$1=="github.com/wailsapp/wails/v3"{print $2}' "$ROOT/go.mod")"
# wails3 version imprime em stderr — capturar os dois fluxos
WAILS_CUR="$(wails3 version 2>&1 | tr -d '\r' | tail -n1 || true)"
if [ "$WAILS_CUR" != "${WAILS_PIN#v}" ] && [ "$WAILS_CUR" != "$WAILS_PIN" ]; then
  [ "$SKIP_INSTALL" -eq 1 ] && die "wails3 ${WAILS_PIN} não encontrado e --skip-install dado"
  info "instalando wails3 ${WAILS_PIN} (pin do go.mod)"
  go install "github.com/wailsapp/wails/v3/cmd/wails3@${WAILS_PIN}"
fi
info "wails3: $WAILS_CUR"
gcc --version | head -1 || warn="sem gcc (build nativo CGO vai falhar; use --arch=arm64 purego)"; true

# ------------------------------------------- raiz de build (fs Linux no WSL)
BUILD_ROOT="$ROOT"
case "$ROOT" in
  /mnt/*)
    BUILD_ROOT="${BUILD_WORKDIR:-$HOME/ff-resources-linux-build}"
    info "repo em drvfs ($ROOT): sincronizando cópia Linux para $BUILD_ROOT"
    mkdir -p "$BUILD_ROOT"
    rsync -a \
      --exclude='.git/' --exclude='node_modules/' --exclude='bin/' --exclude='dist/' --exclude='.task/' \
      --exclude='testdata/' --exclude='*.exe' \
      --exclude='**/frontend/out/' --exclude='**/frontend/dist/' \
      "$ROOT"/ "$BUILD_ROOT"/
    ;;
esac
[ "$CROSS" -eq 1 ] && info "CROSS amd64->arm64 via -tags purego (backend experimental; binário não executa neste host)"

# --------------------------------------------------- gate funcional de release
info "gate funcional: export/import multi-escopo em todos os formatos (go test -tags release)"
(cd "$BUILD_ROOT" && go test -tags release -count=1 -run '^TestReleaseGate' \
  ./internal/families/white/service/export ./internal/families/ffx/service) \
  || die "gate funcional de release falhou"

# ------------------------------------------------------------------- build
BUILT=()
for app in "${APPS[@]}"; do
  name="$(bin_name "$app")" || die "app desconhecido: $app (use ffx,ff13,launcher)"
  info "build $app (GOOS=linux GOARCH=$TARGET_ARCH)"
  (
    cd "$BUILD_ROOT/apps/$app"
    if [ "$CROSS" -eq 1 ]; then
      wails3 build -tags purego GOOS=linux GOARCH=arm64
      mv -f "bin/$name" "bin/$name-linux-arm64"
    else
      wails3 build GOOS=linux
    fi
  )
  out="$BUILD_ROOT/apps/$app/bin/$name"
  [ "$CROSS" -eq 1 ] && out="$BUILD_ROOT/apps/$app/bin/$name-linux-arm64"
  [ -f "$out" ] || die "binário não gerado: $out"
  chmod +x "$out"
  info "ok: $out ($(du -h "$out" | cut -f1)) — $(file -b "$out" | cut -c1-80)"
  BUILT+=("$app")
done

# --------------------------------------------------------------- empacotar
TRAIN="$(tr -d '[:space:]' < "$BUILD_ROOT/VERSION")"
STAGE="$BUILD_ROOT/dist/release-linux/$TRAIN-linux-$TARGET_ARCH"
SMOKE_LOG="$BUILD_ROOT/dist/release-linux/smoke-$TARGET_ARCH.log"
if [ "$SKIP_PACKAGE" -eq 0 ]; then
  info "empacotando portable + suíte em $STAGE"
  mkdir -p "$STAGE"
  for app in "${BUILT[@]}"; do
    # O launcher não é publicado solto: só existe na suíte (todos os apps).
    [ "$app" = "launcher" ] && continue
    name="$(bin_name "$app")"
    src="$BUILD_ROOT/apps/$app/bin/$name"; [ "$CROSS" -eq 1 ] && src="$src-linux-arm64"
    zip -q -j "$STAGE/$name-$TRAIN-portable-linux-$TARGET_ARCH.zip" "$src"
  done

  if [ "${#BUILT[@]}" -eq 3 ]; then
    # Staging da suíte é reconstruído a cada run (só o zip final fica no stage)
    SUITE="$STAGE/suite"; rm -rf "$SUITE"; mkdir -p "$SUITE/ffx" "$SUITE/ff13"
    cp -a "$BUILD_ROOT/apps/launcher/bin/launcher$([ "$CROSS" -eq 1 ] && echo -linux-arm64)" "$SUITE/launcher"
    cp -a "$BUILD_ROOT/apps/ffx/bin/spira$([ "$CROSS" -eq 1 ] && echo -linux-arm64)" "$SUITE/ffx/spira"
    cp -a "$BUILD_ROOT/apps/ff13/bin/pulse$([ "$CROSS" -eq 1 ] && echo -linux-arm64)" "$SUITE/ff13/pulse"
    cp -a "$BUILD_ROOT/assets" "$SUITE/assets"
    cp -a "$BUILD_ROOT/VERSION" "$SUITE/VERSION"
    # manifest da suíte Linux: caminhos sem .exe (o do repo é o do Windows)
    sed 's/\.exe"/"/g' "$BUILD_ROOT/manifest.json" > "$SUITE/manifest.json"
    printf '{\n  "release": "%s",\n  "launcher": "%s",\n  "ffx": "%s",\n  "ff13": "%s"\n}\n' "$TRAIN" \
      "$(tr -d '[:space:]' < "$BUILD_ROOT/apps/launcher/VERSION")" \
      "$(tr -d '[:space:]' < "$BUILD_ROOT/apps/ffx/VERSION")" \
      "$(tr -d '[:space:]' < "$BUILD_ROOT/apps/ff13/VERSION")" > "$SUITE/versions.json"
    cat > "$SUITE/README-LINUX.txt" <<'EOF'
ff-resources (Linux, portable)
==============================
Extraia e rode ./launcher (ele abre o spira/pulse ao lado).
Dependências de runtime (stack GTK4/WebKitGTK 6.0 do Wails v3.1):
  Ubuntu/Debian: sudo apt install libgtk-4-1 libwebkitgtk-6.0-4
  Fedora:        sudo dnf install gtk4 webkitgtk6.0
  Arch:          sudo pacman -S gtk4 webkitgtk-6.0
Distros sem WebKitGTK 6.0 (Ubuntu 22.04, Debian 12) não são suportadas.
EOF
    (cd "$SUITE/ffx" && chmod +x spira); (cd "$SUITE/ff13" && chmod +x pulse); chmod +x "$SUITE/launcher"
    rm -f "$STAGE/ff-resources-suite-linux-$TARGET_ARCH.zip"
    (cd "$SUITE" && zip -qr "$STAGE/ff-resources-suite-linux-$TARGET_ARCH.zip" .)
  else
    info "suíte pulada (só ${#BUILT[@]} app(s) buildado(s); suíte exige ffx+ff13+launcher)"
  fi

  (cd "$STAGE" && sha256sum -- *.zip > SHA256SUMS)
  ls -lh "$STAGE"

  if [ "$BUILD_ROOT" != "$ROOT" ]; then
    info "copiando artefatos de volta para $ROOT/dist/release-linux/"
    mkdir -p "$ROOT/dist/release-linux/$TRAIN-linux-$TARGET_ARCH"
    # sincroniza só o stage desta versão (remove staging velho, ex. assets aninhado de runs anteriores)
    rsync -a --delete "$BUILD_ROOT/dist/release-linux/$TRAIN-linux-$TARGET_ARCH/" \
      "$ROOT/dist/release-linux/$TRAIN-linux-$TARGET_ARCH/"
  fi
fi

# ---------------------------------------------------------------- smoke test
if [ "$SKIP_SMOKE" -eq 1 ]; then
  info "smoke test pulado (--skip-smoke)"
elif [ "$CROSS" -eq 1 ]; then
  info "smoke: artefato arm64 NÃO executa neste host x86_64 — tentando registrar o erro (não apaga nada)"
  : > "$SMOKE_LOG"
  timeout 5 "$BUILD_ROOT/apps/ff13/bin/pulse-linux-arm64" >>"$SMOKE_LOG" 2>&1 || true
  echo "smoke arm64: SKIP (cross, sem hardware/qemu) — ver $(file -b "$BUILD_ROOT/apps/ff13/bin/pulse-linux-arm64" | cut -c1-60)" | tee -a "$SMOKE_LOG"
else
  smoke_bin="$BUILD_ROOT/apps/launcher/bin/launcher"
  [ -d "$BUILD_ROOT/dist/release-linux/$TRAIN-linux-$TARGET_ARCH/suite" ] && \
    smoke_bin="$BUILD_ROOT/dist/release-linux/$TRAIN-linux-$TARGET_ARCH/suite/launcher"
  info "smoke: tentando executar $smoke_bin (timeout 8s)"
  : > "$SMOKE_LOG"
  set +e
  (cd "$(dirname "$smoke_bin")" && timeout 8 "$smoke_bin") >>"$SMOKE_LOG" 2>&1
  rc=$?
  set -e
  if [ "$rc" -eq 124 ]; then
    echo "smoke: OK — GUI viva até o timeout (rc=124), log em $SMOKE_LOG"
  else
    echo "smoke: INCONCLUSIVO/FALHOU (rc=$rc) — artefatos mantidos, ver $SMOKE_LOG" >&2
    head -20 "$SMOKE_LOG" >&2 || true
  fi
  if [ "$BUILD_ROOT" != "$ROOT" ]; then cp -a "$SMOKE_LOG" "$ROOT/dist/release-linux/" 2>/dev/null || true; fi
fi

info "build Linux concluído (${TRAIN}-linux-${TARGET_ARCH}). NENHUM release publicado (sem gh/tag/VERSION)."
ls -R "$BUILD_ROOT/dist/release-linux" 2>/dev/null | head -40 || true
