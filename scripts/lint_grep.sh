#!/usr/bin/env bash
# Both grep and git grep use status 1 for an empty result. Stop the scan on
# any other failure, even in a pipeline or a multi-command substitution.
lint_grep() {
  local status=0
  "$@" || status=$?
  if (( status > 1 )); then
    exit "$status"
  fi
}
