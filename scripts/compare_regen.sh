#!/usr/bin/env bash

set -euo pipefail

usage() {
	cat <<'EOF'
Usage: compare_regen.sh [options]

Regenerate a Loom application twice:
1. With the application's pinned Loom dependency.
2. With the local loom checkout replacing github.com/CaliLuke/loom.

Then write the generated trees, logs, unified diff, and a compact summary to an
output directory.

Options:
  --target-repo PATH      Target application repository. Required.
  --design-package PKG    Design package to generate. Default: <module>/design
  --output-dir PATH       Directory for artifacts. Default:
                          /tmp/loom-regen-compare-<repo>-<timestamp>
  --loom-root PATH        Local loom checkout. Default: current repo root
  --loom-mcp-root PATH    Replace the module declared by this local loom-mcp
                          checkout. Default: none
  --baseline-label NAME   Label for pinned dependency output. Default: baseline
  --candidate-label NAME  Label for local loom output. Default: candidate
  --keep-temp             Keep the temporary modfile directory.
  --help                  Show this help.
EOF
}

die() {
	printf 'error: %s\n' "$*" >&2
	exit 1
}

abs_path() {
	local path="$1"
	if [[ -d "$path" ]]; then
		(
			cd "$path"
			pwd
		)
		return
	fi
	local dir base
	dir="$(dirname "$path")"
	base="$(basename "$path")"
	(
		cd "$dir"
		printf '%s/%s\n' "$(pwd)" "$base"
	)
}

repo_name_from_path() {
	basename "$1" | tr '[:upper:]' '[:lower:]' | tr -cs '[:alnum:]' '-'
}

target_repo=""
loom_root="$(pwd)"
loom_mcp_root=""
output_dir=""
design_package=""
baseline_label="baseline"
candidate_label="candidate"
keep_temp=0

while [[ $# -gt 0 ]]; do
	case "$1" in
		--target-repo)
			target_repo="${2:?missing value for --target-repo}"
			shift 2
			;;
		--design-package)
			design_package="${2:?missing value for --design-package}"
			shift 2
			;;
		--output-dir)
			output_dir="${2:?missing value for --output-dir}"
			shift 2
			;;
		--loom-root)
			loom_root="${2:?missing value for --loom-root}"
			shift 2
			;;
		--loom-mcp-root)
			loom_mcp_root="${2:?missing value for --loom-mcp-root}"
			shift 2
			;;
		--baseline-label)
			baseline_label="${2:?missing value for --baseline-label}"
			shift 2
			;;
		--candidate-label)
			candidate_label="${2:?missing value for --candidate-label}"
			shift 2
			;;
		--keep-temp)
			keep_temp=1
			shift
			;;
		--help|-h)
			usage
			exit 0
			;;
		*)
			die "unknown argument: $1"
			;;
	esac
done

[[ -n "$target_repo" ]] || die "--target-repo is required"
target_repo="$(abs_path "$target_repo")"
loom_root="$(abs_path "$loom_root")"
if [[ -n "$loom_mcp_root" ]]; then
	loom_mcp_root="$(abs_path "$loom_mcp_root")"
fi

[[ -d "$target_repo" ]] || die "target repo does not exist: $target_repo"
[[ -f "$target_repo/go.mod" ]] || die "target repo is missing go.mod: $target_repo"
[[ -f "$loom_root/go.mod" ]] || die "loom root is missing go.mod: $loom_root"
if [[ -n "$loom_mcp_root" ]]; then
	[[ -f "$loom_mcp_root/go.mod" ]] || die "loom-mcp root is missing go.mod: $loom_mcp_root"
	loom_mcp_module="$(cd "$loom_mcp_root" && GOWORK=off go list -m -f '{{.Path}}')"
	[[ "$loom_mcp_module" =~ ^github\.com/CaliLuke/loom-mcp(/v[0-9]+)?$ ]] ||
		die "unexpected loom-mcp module: $loom_mcp_module"
fi

target_module="$(cd "$target_repo" && GOWORK=off go list -m -f '{{.Path}}')"
if [[ -z "$design_package" ]]; then
	design_package="${target_module}/design"
fi

if [[ -z "$output_dir" ]]; then
	timestamp="$(date +%Y%m%d-%H%M%S)"
	output_dir="/tmp/loom-regen-compare-$(repo_name_from_path "$target_repo")-${timestamp}"
fi
output_dir="$(abs_path "$output_dir")"

baseline_root="${output_dir}/${baseline_label}"
candidate_root="${output_dir}/${candidate_label}"
baseline_gen="${baseline_root}/gen"
candidate_gen="${candidate_root}/gen"
baseline_log="${output_dir}/${baseline_label}.log"
candidate_log="${output_dir}/${candidate_label}.log"
diff_patch="${output_dir}/diff.patch"
summary_file="${output_dir}/summary.txt"
commands_file="${output_dir}/commands.txt"

mkdir -p "$baseline_root" "$candidate_root"

temp_dir="$(mktemp -d "${TMPDIR:-/tmp}/loom-regen-compare.XXXXXX")"
cleanup() {
	if [[ "$keep_temp" -eq 0 ]]; then
		rm -rf "$temp_dir"
	else
		printf 'kept temp dir: %s\n' "$temp_dir"
	fi
}
trap cleanup EXIT

cp "$target_repo/go.mod" "$temp_dir/go.mod"
if [[ -f "$target_repo/go.sum" ]]; then
	cp "$target_repo/go.sum" "$temp_dir/go.sum"
fi
(
	cd "$temp_dir"
	export GOWORK=off
	go mod edit -replace "github.com/CaliLuke/loom=${loom_root}"
	if [[ -n "$loom_mcp_root" ]]; then
		go mod edit -replace "${loom_mcp_module}=${loom_mcp_root}"
		cd "$target_repo"
		selected="$(go list -mod=mod -modfile="$temp_dir/go.mod" -m -f '{{with .Replace}}{{.Dir}}{{end}}' "$loom_mcp_module")"
		[[ "$selected" -ef "$loom_mcp_root" ]] ||
			die "candidate does not select $loom_mcp_module from $loom_mcp_root"
	fi
)

cat >"$commands_file" <<EOF
target_repo=$target_repo
design_package=$design_package
loom_root=$loom_root
loom_mcp_root=$loom_mcp_root
baseline_command=(cd $target_repo && env GOWORK=off GOFLAGS=-mod=mod go run github.com/CaliLuke/loom/cmd/loom gen $design_package -o $baseline_root)
candidate_command=(cd $target_repo && env GOWORK=off GOFLAGS=-mod=mod\ -modfile=$temp_dir/go.mod go run github.com/CaliLuke/loom/cmd/loom gen $design_package -o $candidate_root)
EOF

printf 'Generating pinned baseline into %s\n' "$baseline_root"
(
	cd "$target_repo"
	env GOWORK=off GOFLAGS='-mod=mod' \
		go run github.com/CaliLuke/loom/cmd/loom gen "$design_package" -o "$baseline_root"
) >"$baseline_log" 2>&1

printf 'Generating local candidate into %s\n' "$candidate_root"
(
	cd "$target_repo"
	env GOWORK=off GOFLAGS="-mod=mod -modfile=$temp_dir/go.mod" \
		go run github.com/CaliLuke/loom/cmd/loom gen "$design_package" -o "$candidate_root"
) >"$candidate_log" 2>&1

printf 'Writing diff artifacts into %s\n' "$output_dir"
# Redirect the group so a failure to open the patch cannot look like diff's
# exit status 1 (the two trees differ).
{
	diff -ruN "$baseline_gen" "$candidate_gen" || {
		status=$?
		[[ "$status" == 1 ]] || die "diff failed with status $status"
	}
} >"$diff_patch"

python3 - "$baseline_gen" "$candidate_gen" "$summary_file" <<'PY'
import collections
import filecmp
import os
import sys

baseline = sys.argv[1]
candidate = sys.argv[2]
summary_path = sys.argv[3]

changed = []
left_only = []
right_only = []

def walk(rel):
    left = os.path.join(baseline, rel)
    right = os.path.join(candidate, rel)
    cmp = filecmp.dircmp(left, right, ignore=[])
    _, different, errors = filecmp.cmpfiles(left, right, cmp.common_files, shallow=False)
    for name in sorted(cmp.common_funny + errors):
        sys.exit(f"cannot compare {os.path.join(rel, name)}: incompatible types or read error")
    left_only.extend(os.path.join(rel, name) for name in sorted(cmp.left_only))
    right_only.extend(os.path.join(rel, name) for name in sorted(cmp.right_only))
    changed.extend(os.path.join(rel, name) for name in sorted(different))
    for name in sorted(cmp.common_dirs):
        walk(os.path.join(rel, name))

walk("")

all_changed = sorted(set(changed + left_only + right_only))
bucket_counts = collections.Counter()
for rel in all_changed:
    top = rel.split(os.sep, 1)[0] if rel else "."
    bucket_counts[top] += 1

with open(summary_path, "w", encoding="utf-8") as fh:
    fh.write(f"baseline={baseline}\n")
    fh.write(f"candidate={candidate}\n")
    fh.write(f"changed_entries={len(all_changed)}\n")
    fh.write(f"differing_files={len(changed)}\n")
    fh.write(f"only_in_baseline={len(left_only)}\n")
    fh.write(f"only_in_candidate={len(right_only)}\n\n")
    fh.write("Top-level buckets:\n")
    for bucket, count in sorted(bucket_counts.items(), key=lambda item: (-item[1], item[0])):
        fh.write(f"  {bucket}: {count}\n")

    def write_section(title, items):
        fh.write(f"\n{title} ({len(items)}):\n")
        limit = 50
        for item in items[:limit]:
            fh.write(f"  {item}\n")
        if len(items) > limit:
            fh.write(f"  ... {len(items) - limit} more\n")

    write_section("Differing files", changed)
    write_section("Only in baseline", left_only)
    write_section("Only in candidate", right_only)
PY

printf '\nArtifacts:\n'
printf '  baseline gen: %s\n' "$baseline_gen"
printf '  candidate gen: %s\n' "$candidate_gen"
printf '  summary: %s\n' "$summary_file"
printf '  diff: %s\n' "$diff_patch"
printf '  baseline log: %s\n' "$baseline_log"
printf '  candidate log: %s\n' "$candidate_log"
printf '  commands: %s\n' "$commands_file"
printf '\nSummary preview:\n'
sed -n '1,20p' "$summary_file"
