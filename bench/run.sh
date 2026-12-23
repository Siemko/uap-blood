#!/usr/bin/env bash
# Checks that uap-go and this port agree on every field, then times them against each other.
# Usage: bench/run.sh [rounds]
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p build
python3 bench/corpus.py
(cd bench/go && go build -o ../../build/uap_bench_go .)
blood build uap_bench.main -o build/uap_bench_blood

for input in uas build/corpus.txt; do
  ./build/uap_bench_go dump "$input" > build/go.tsv
  ./build/uap_bench_blood dump "$input" > build/blood.tsv
  cmp build/go.tsv build/blood.tsv
  echo "$input: $(wc -l < build/blood.tsv | tr -d ' ') lines agree"
done

# Whole processes, so each time includes reading and compiling the definitions once.
for workload in new cold cold-parse cold-16 hot hot-16 parser parser-with-options \
  cache-1024 cache-2048 cache-3072 cache-4096; do
  case "$workload" in
    cache-*) input=uas ;;
    *) input=build/distinct.txt ;;
  esac
  hyperfine --shell=none --warmup 1 --runs "${1:-10}" \
    --export-json "build/$workload.json" --export-markdown "build/$workload.md" \
    --command-name "uap-go $workload" "build/uap_bench_go $workload $input" \
    --command-name "uap-blood $workload" "build/uap_bench_blood $workload $input"
done
