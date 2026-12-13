#!/usr/bin/env bash
set -euo pipefail

release_url=https://github.com/runm717123/cfgm/releases
work_dir=
staged_binary=

fail() {
  printf 'cfgm installer: %s\n' "$*" >&2
  exit 1
}

cleanup() {
  if [[ -n $staged_binary ]]; then
    rm -f -- "$staged_binary"
  fi
  if [[ -n $work_dir ]]; then
    rm -rf -- "$work_dir"
  fi
}

download() {
  curl --disable --fail --silent --show-error --location \
    --proto '=https' --proto-redir '=https' \
    --connect-timeout 15 --max-time 120 --retry 2 \
    --output "$2" -- "$1"
}

main() {
  if (( $# != 0 )); then
    fail 'This installer takes no arguments.'
  fi
  if [[ $(uname -s) != Linux || $(uname -m) != x86_64 ]]; then
    fail 'This installer supports Linux x86_64 only.'
  fi
  if (( EUID == 0 )); then
    fail 'Run the installer as your regular user without sudo.'
  fi
  if [[ ${HOME:-} != /* ]]; then
    fail 'HOME must be set to an absolute path.'
  fi

  local tool
  for tool in curl gzip sha256sum tar mktemp mkdir install mv rm; do
    command -v "$tool" >/dev/null || fail "Required command is missing: $tool"
  done

  local bin_dir="${HOME%/}/.local/bin"
  local target="$bin_dir/cfgm"
  if [[ -L $target || ( -e $target && ! -f $target ) ]]; then
    fail "Cannot replace $target. Move it aside or use the manual installation steps."
  fi

  trap cleanup EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  work_dir=$(mktemp -d)

  download "$release_url/latest/download/SHA256SUMS" "$work_dir/SHA256SUMS" ||
    fail "Could not download checksums from the latest release. See $release_url."

  local number='(0|[1-9][0-9]*)'
  local tag_pattern="v${number}\.${number}\.${number}(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?"
  local checksum_pattern="^[[:xdigit:]]{64}  (cfgm_(${tag_pattern})_linux_amd64\.tar\.gz)$"
  if [[ ! $(<"$work_dir/SHA256SUMS") =~ $checksum_pattern ]]; then
    fail 'The latest release has an invalid Linux x86_64 checksum file.'
  fi
  local archive=${BASH_REMATCH[1]}
  local tag=${BASH_REMATCH[2]}

  # Use the tag named by the checksum so both files refer to the same release.
  download "$release_url/download/$tag/$archive" "$work_dir/$archive" ||
    fail "Could not download $archive. See $release_url."
  (cd -- "$work_dir" && sha256sum --check --strict --status SHA256SUMS) ||
    fail "Checksum verification failed for $archive."
  tar -xzOf "$work_dir/$archive" -- cfgm > "$work_dir/cfgm" ||
    fail "Could not extract cfgm from $archive."
  [[ -s $work_dir/cfgm ]] || fail "The cfgm executable in $archive is empty."

  mkdir -p -- "$bin_dir"
  # Stage in the destination directory so replacement uses a single rename.
  staged_binary=$(mktemp -- "$bin_dir/.cfgm-install.XXXXXX")
  install -m 755 -- "$work_dir/cfgm" "$staged_binary"
  mv -fT -- "$staged_binary" "$target"
  staged_binary=

  printf 'Installed cfgm %s to %s\n' "$tag" "$target"
  if [[ $(type -P cfgm) != "$target" ]]; then
    printf '%s\n' 'To use this installation by name, put $HOME/.local/bin first on PATH.' \
      '  Bash or Zsh: export PATH="$HOME/.local/bin:$PATH"' \
      '  Fish:        fish_add_path --move "$HOME/.local/bin"'
  fi
  printf 'Check the installation with: %q --version\n' "$target"
}

main "$@"
