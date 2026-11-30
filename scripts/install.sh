#!/bin/sh
# One-line installer for the bili CLI (and optionally the 12 Claude/Codex skills).
# No Go toolchain required — downloads a prebuilt binary from GitHub Releases
# and verifies its SHA256 checksum before installing.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.sh | sh
#   curl -fsSL https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.sh | sh -s -- --skills
#   curl -fsSL https://raw.githubusercontent.com/venciallee/bilibili-agent-skill/main/scripts/install.sh | sh -s -- --skills --codex
#
# Environment overrides:
#   VERSION      Release tag (e.g. v1.0.0); defaults to latest GitHub Release
#   INSTALL_DIR  Binary install directory; defaults to ~/.local/bin
#   SKILLS_DIR   Skills directory when --skills is passed; defaults to ~/.claude/skills

set -eu

REPO="${BILI_REPO:-venciallee/bilibili-agent-skill}"
MIRROR="${BILI_MIRROR:-}"
RELEASE_BASE="${BILI_RELEASE_BASE_URL:-https://github.com/${REPO}/releases}"
ARCHIVE_BASE="${BILI_ARCHIVE_BASE_URL:-https://github.com/${REPO}/archive/refs}"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
SKILLS_DIR="${SKILLS_DIR:-}"
VERSION="${VERSION:-}"
INSTALL_SKILLS=0

usage() {
  cat <<'EOF'
bili 一键安装脚本（无需安装 Go，自动下载预编译二进制并校验 SHA256）

用法:
  install.sh [选项]

选项:
  --version <tag>       指定版本（如 v1.1.0），默认安装最新 Release
  --dir <path>          二进制安装目录（默认 ~/.local/bin）
  --mirror <prefix>     GitHub 下载镜像前缀（如 https://gh-proxy.com/），也可用环境变量 BILI_MIRROR
  --skills              同时把 13 个 bili-* skill 装到 ~/.claude/skills
  --codex               搭配 --skills 使用，装到 ~/.codex/skills
  --skills-dir <path>   自定义 skill 安装目录（隐含 --skills）
  -h, --help            显示帮助
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)
      [ "$#" -ge 2 ] || { echo "缺少 --version 参数" >&2; exit 2; }
      VERSION="$2"
      shift 2
      ;;
    --dir)
      [ "$#" -ge 2 ] || { echo "缺少 --dir 参数" >&2; exit 2; }
      INSTALL_DIR="$2"
      shift 2
      ;;
    --mirror)
      [ "$#" -ge 2 ] || { echo "缺少 --mirror 参数" >&2; exit 2; }
      MIRROR="$2"
      shift 2
      ;;
    --skills)
      INSTALL_SKILLS=1
      shift
      ;;
    --codex)
      INSTALL_SKILLS=1
      SKILLS_DIR="$HOME/.codex/skills"
      shift
      ;;
    --skills-dir)
      [ "$#" -ge 2 ] || { echo "缺少 --skills-dir 参数" >&2; exit 2; }
      INSTALL_SKILLS=1
      SKILLS_DIR="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "未知参数: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

apply_mirror() {
  if [ -z "$MIRROR" ]; then
    printf '%s' "$1"
    return
  fi
  case "$MIRROR" in
    */) printf '%s%s' "$MIRROR" "$1" ;;
    *)  printf '%s/%s' "$MIRROR" "$1" ;;
  esac
}

need_cmd() {
  if ! command -v "$1" >/dev/null 2>&1; then
    echo "错误: 找不到命令 $1，请先安装。" >&2
    exit 1
  fi
}

need_cmd curl
need_cmd tar

detect_os() {
  case "$(uname -s)" in
    Darwin) echo "darwin" ;;
    Linux)  echo "linux" ;;
    *)
      echo "错误: 当前系统 $(uname -s) 不受 install.sh 支持。Windows 请使用 scripts/install.ps1。" >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64)   echo "amd64" ;;
    arm64|aarch64)  echo "arm64" ;;
    *)
      echo "错误: 当前架构 $(uname -m) 暂无预编译包，请改用 go install github.com/${REPO}/cmd/bili@latest" >&2
      exit 1
      ;;
  esac
}

sha256_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    echo ""
  fi
}

resolve_version() {
  if [ -n "$VERSION" ]; then
    case "$VERSION" in
      v*) echo "$VERSION" ;;
      *)  echo "v$VERSION" ;;
    esac
    return
  fi

  # Follow /releases/latest redirect instead of calling the rate-limited REST API.
  latest_url="$(apply_mirror "${RELEASE_BASE}/latest")"
  final_url="$(curl -fsSL -o /dev/null -w '%{url_effective}' "$latest_url" 2>/dev/null || true)"
  tag="$(printf '%s' "$final_url" | sed -n 's|.*/tag/\([^/?#]*\).*|\1|p')"
  if [ -z "$tag" ]; then
    echo "错误: 暂时没有找到已发布的预编译 Release（${RELEASE_BASE}/latest）。" >&2
    echo "如果国内网络访问 GitHub 超时，可加 --mirror <镜像前缀> 或设置 BILI_MIRROR；有 Go 1.22+ 也可用：" >&2
    echo "  go install github.com/${REPO}/cmd/bili@latest" >&2
    exit 1
  fi
  echo "$tag"
}

OS="$(detect_os)"
ARCH="$(detect_arch)"
TAG="$(resolve_version)"
VER="${TAG#v}"
ARCHIVE="bili_${VER}_${OS}_${ARCH}.tar.gz"
DOWNLOAD_URL="$(apply_mirror "${RELEASE_BASE}/download/${TAG}/${ARCHIVE}")"
CHECKSUM_URL="$(apply_mirror "${RELEASE_BASE}/download/${TAG}/checksums.txt")"

TMPDIR="$(mktemp -d)"
cleanup() { rm -rf "$TMPDIR"; }
trap cleanup EXIT INT TERM

echo "正在下载 bili ${TAG} (${OS}/${ARCH})..."
curl -fsSL "$DOWNLOAD_URL" -o "${TMPDIR}/${ARCHIVE}"

if curl -fsSL "$CHECKSUM_URL" -o "${TMPDIR}/checksums.txt" 2>/dev/null; then
  expected="$(awk -v f="$ARCHIVE" '$2 == f || $2 == "*"f {print $1; exit}' "${TMPDIR}/checksums.txt")"
  actual="$(sha256_file "${TMPDIR}/${ARCHIVE}")"
  if [ -n "$expected" ] && [ -n "$actual" ]; then
    if [ "$expected" != "$actual" ]; then
      echo "错误: SHA256 校验失败（期望 ${expected}，实际 ${actual}），已中止安装。" >&2
      exit 1
    fi
    echo "SHA256 校验通过。"
  fi
fi

tar -xzf "${TMPDIR}/${ARCHIVE}" -C "$TMPDIR"
mkdir -p "$INSTALL_DIR"
install -m 755 "${TMPDIR}/bili" "${INSTALL_DIR}/bili" 2>/dev/null || {
  cp "${TMPDIR}/bili" "${INSTALL_DIR}/bili"
  chmod 755 "${INSTALL_DIR}/bili"
}

echo "已安装到 ${INSTALL_DIR}/bili（$("${INSTALL_DIR}/bili" version)）"

if [ "$INSTALL_SKILLS" -eq 1 ]; then
  target_skills="${SKILLS_DIR:-$HOME/.claude/skills}"
  echo "正在下载并安装 13 个 bili-* skill 到 ${target_skills}..."
  src_archive="${TMPDIR}/repo.tar.gz"
  tag_src_url="$(apply_mirror "${ARCHIVE_BASE}/tags/${TAG}.tar.gz")"
  main_src_url="$(apply_mirror "${ARCHIVE_BASE}/heads/main.tar.gz")"
  if ! curl -fsSL "$tag_src_url" -o "$src_archive" 2>/dev/null; then
    curl -fsSL "$main_src_url" -o "$src_archive"
  fi
  mkdir -p "${TMPDIR}/src"
  tar -xzf "$src_archive" -C "${TMPDIR}/src"
  repo_dir="$(find "${TMPDIR}/src" -mindepth 1 -maxdepth 1 -type d | head -n 1)"
  mkdir -p "$target_skills"
  cp -R "${repo_dir}"/skills/bili-* "$target_skills/"
  echo "已安装 13 个 skill 到 ${target_skills}"
fi

case ":${PATH}:" in
  *":${INSTALL_DIR}:"*)
    echo "可以直接运行：bili --help"
    ;;
  *)
    echo ""
    echo "提示: ${INSTALL_DIR} 还没有加入 PATH。执行下面一行即可生效："
    case "${SHELL:-}" in
      */zsh)
        echo "  echo 'export PATH=\"${INSTALL_DIR}:\$PATH\"' >> ~/.zshrc && source ~/.zshrc"
        ;;
      *)
        echo "  echo 'export PATH=\"${INSTALL_DIR}:\$PATH\"' >> ~/.bashrc && source ~/.bashrc"
        ;;
    esac
    ;;
esac
