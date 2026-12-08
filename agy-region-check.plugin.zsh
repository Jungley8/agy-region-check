agycheck() {
  local bin candidate
  bin=$(whence -p agycheck 2>/dev/null)
  if [[ -z $bin ]]; then
    for candidate in "$HOME/go/bin/agycheck" /opt/homebrew/bin/agycheck /usr/local/bin/agycheck; do
      [[ -x $candidate ]] && { bin=$candidate; break }
    done
  fi
  if [[ -z $bin ]]; then
    print -u2 "agycheck: not installed. Run: go install github.com/Jungley8/agy-region-check/cmd/agycheck@latest"
    return 127
  fi
  "$bin" "$@"
}
