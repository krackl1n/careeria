#!/bin/sh
set -eu
cd .local/workspace/build/runner
check_runtime() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum -c -
  else
    shasum -a 256 -c -
  fi
}
fetch_runtime() {
  if [ ! -f "$1" ]; then
    curl -fsSL --retry 3 "https://runno.dev/langs/$1" -o "$1.part"
    printf '%s  %s\n' "$2" "$1.part" | check_runtime
    mv "$1.part" "$1"
  fi
  printf '%s  %s\n' "$2" "$1" | check_runtime
}
fetch_runtime python-3.11.3.wasm 658cb6add2bbf8dfe84d67fb85430956d5a8b2b1d694d33432d654cdf048f813
fetch_runtime python-3.11.3.tar.gz 8c42694e45f2f1162114c70507c3da4c7cf983663e2b95660af521a9685d2a0c
fetch_runtime wasmedge_quickjs.wasm 85922baafd4385bc908d766989948df9ab28f8f0c8afd2ab6b35a4950570d0f6
