#!/usr/bin/env bash
#
# mayhem/build.sh — build this repo's go-fuzz harness(es) as sanitized libFuzzer
# binaries (OSS-Fuzz Go path: go-fuzz-build -libfuzzer + clang link). EDIT per repo.
#
# Runs inside the commit image (GO mayhem/Dockerfile) as `mayhem` in /mayhem.
# GOROOT/GOPATH/GOMODCACHE are pinned by the Dockerfile ENV (under /opt/toolchains —
# absolute, $HOME-independent).
#
# AIR-GAPPED CONTRACT (SPEC §6.5): the PATCH tier re-runs THIS script OFFLINE.
#   - This FIRST build (in CI, online) populates the module cache under $GOMODCACHE.
#   - The module cache doubles as a FILE PROXY at $GOMODCACHE/cache/download. We set
#     GOPROXY to that file proxy FIRST, network LAST: the offline re-run resolves
#     entirely from the cache, and the network fallback only fills cache-misses on
#     this first online build. -mod=mod lets go-fuzz-build's `go get` of go-fuzz-dep
#     update go.mod from the cache. (GOPROXY=off is NOT enough — it blocks reading
#     the version list from the cache, which `go get` needs.)
#   - For a FULLY self-contained tree instead: `go mod vendor` and build -mod=vendor.
set -euo pipefail

[ -n "${SOURCE_DATE_EPOCH:-}" ] || unset SOURCE_DATE_EPOCH

: "${CC:=clang}" ; : "${CXX:=clang++}" ; : "${LIB_FUZZING_ENGINE:=-fsanitize=fuzzer}"
# OSS-Fuzz Go path is ASan-only for the libFuzzer link (keep ASan regardless of base default).
: "${SANITIZER_FLAGS=-fsanitize=address}"
: "${MAYHEM_JOBS:=$(nproc)}"
export CC CXX LIB_FUZZING_ENGINE SANITIZER_FLAGS MAYHEM_JOBS
# DWARF < 4 (SPEC §6.2 item 10); the shim is the first CU.
: "${GO_DEBUG_FLAGS:=-g -gdwarf-3}"

# Resolve modules offline-first from the in-image cache; network only as a fallback.
# $(go env GOMODCACHE) reads the pinned ENV, so it is correct under ANY $HOME.
export GOFLAGS="${GOFLAGS:--mod=mod}"
export GOPROXY="${GOPROXY:-file://$(go env GOMODCACHE)/cache/download,https://proxy.golang.org,direct}"

cd "$SRC"
go version

# go-fuzz-build needs the go-fuzz-dep package on the module graph. With -mod=mod +
# the file-proxy GOPROXY this resolves from the cache offline (no-op if already present).
go get github.com/dvyukov/go-fuzz/go-fuzz-dep

TARGETS="dql_parse rdf_parse json_mutation dql_mutation schema_parse gql_schema types_tokenize gql_request"
OUT="$SRC/build"          # /build is gitignored upstream, so git clean -ffdX removes it
mkdir -p "$OUT"

# lsan_off.cc: no LeakSanitizer; compiled with DWARF 3 and linked first (Go's own objects carry DWARF 5).
LSAN_O="$OUT/lsan_off.o"
$CXX $SANITIZER_FLAGS $GO_DEBUG_FLAGS -c "$SRC/mayhem/lsan_off.cc" -o "$LSAN_O"

# The pinned go-fuzz-build already exports LLVMFuzzerInitialize (cgo wrapper that waits for the Go runtime
# init), so the template's go_runtime_ready.c shim would be a duplicate definition and is not linked.

for TARGET in $TARGETS; do
  echo "=== building $TARGET (go-fuzz-build -libfuzzer) ==="
  (
    cd "$SRC/mayhem/harness/$TARGET"
    go-fuzz-build -libfuzzer -o "$OUT/$TARGET.a"
  )
  # Link the shim + go-fuzz archive into a libFuzzer binary with clang (ASan).
  $CXX $SANITIZER_FLAGS $LIB_FUZZING_ENGINE $GO_DEBUG_FLAGS "$LSAN_O" \
      "$OUT/$TARGET.a" -o "$OUT/$TARGET"
  # No `grep -q`: under pipefail nm would die of SIGPIPE.
  nm "$OUT/$TARGET" | grep ' T LLVMFuzzerInitialize$' >/dev/null \
    || { echo "build.sh: LLVMFuzzerInitialize missing from $OUT/$TARGET" >&2; exit 1; }
  echo "built $OUT/$TARGET"
done

# Test oracle: upstream's own offline unit tests for the packages the targets fuzz (dql, schema, types, tok,
# graphql/schema, chunker; chunker's json_parser_test.go is //go:build integration and needs a cluster, so
# it is excluded by its tag), compiled with NORMAL flags
# (no sanitizers, no fuzz instrumentation). test.sh only runs these binaries.
for P in dql schema types tok graphql/schema chunker; do
  (cd "$SRC" && go test -c -o "$OUT/${P//\//_}.test" "./$P")
done

echo "build.sh complete"
