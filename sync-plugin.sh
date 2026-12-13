#!/bin/sh
# Match this checkout to the golangci-lint on PATH.
set -eu
cd "$(dirname "$0")"
export GOWORK=off

fail() {
    printf '%s\n' "$*" >&2
    exit 1
}

lint=$(command -v golangci-lint) || fail 'golangci-lint not found on PATH'
work=$(mktemp -d ./.plugin.XXXXXXXX)
trap 'rm -rf "$work"' EXIT
trap 'exit 1' HUP INT TERM

go version -m "$lint" > "$work/host"
host_go=$(awk 'NR == 1 { print $NF }' "$work/host")
local_go=$(go env GOVERSION)
[ "$local_go" = "$host_go" ] ||
    fail "$lint was built with $host_go; select that exact Go toolchain or rebuild golangci-lint with $local_go."
grep -q 'CGO_ENABLED=1$' "$work/host" || fail "$lint must be built with CGO_ENABLED=1 for Go plugins."
trimpath=false
if grep -q -- '-trimpath=true$' "$work/host"; then
    trimpath=true
fi

# The module plugin registry is shared with the host as well as the analysis packages.
cp go.mod "$work/"
if [ -f go.sum ]; then
    cp go.sum "$work/"
fi
printf 'Building for %s (%s, -trimpath=%s)\n' "$lint" "$host_go" "$trimpath"
for module in github.com/golangci/plugin-module-register golang.org/x/tools golang.org/x/mod golang.org/x/sync; do
    version=$(awk -v module="$module" '
        $1 == "dep" && $2 == module {
            version = $3
            if (getline > 0 && $1 == "=>") exit 1
            print version
        }
    ' "$work/host") || fail "$lint uses a replacement for $module; match its source manually."
    [ -n "$version" ] || fail "No version for $module in go version -m $lint"
    printf '  %s %s\n' "$module" "$version"
    go mod edit -require="$module@$version" "$work/go.mod"
done

go mod tidy -modfile="$work/go.mod"
CGO_ENABLED=1 go build -modfile="$work/go.mod" -trimpath="$trimpath" \
    -buildmode=plugin -o "$work/errorsis.so" ./plugin

# Resolve the relative plugin path beside the staged config, not the previous binary.
cp .golangci.yml "$work/"
"$lint" linters --config "$work/.golangci.yml" --enable-only errorsis >/dev/null

# During pre-commit the host's dependency versions are for the plugin only.
if [ "${PLUGIN_CHECK:-}" != 1 ]; then
    mv "$work/go.mod" "$work/go.sum" .
fi
mv "$work/errorsis.so" .
printf 'golangci-lint loaded errorsis.so successfully.\n'
