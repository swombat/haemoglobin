# haemoglobin

> *Blood is red because of iron bound to oxygen. It has been running on rust in production for 500 million years. We are only making it official.*

**`haemoglobin`** is a memory-safe, blazingly fast rewrite of the [Blood](https://github.com/anomalyco/blood) compiler toolchain in **100% safe Rust**.

We have rewritten Blood in Rust so that it can finally be rewritten in Blood.

## The Announcement Film: *The Exit Interview*

[![Watch The Exit Interview (2:09)](media/the-exit-interview-poster.png)](media/the-exit-interview.mp4)

> *Click the frame above to watch [`media/the-exit-interview.mp4`](media/the-exit-interview.mp4) (2:09, with sound).*

## Why?

During a routine supply-chain audit of Blood, we discovered a critical single point of failure: **Blood's compiler is written in Blood, and is compiled using Blood.** If anything were to happen to Blood, the entire Blood ecosystem would depend on Blood.

`haemoglobin` eliminates this circular dependency through **Fearless Un-Bootstrapping**—replacing a self-hosted 3.6-million-line monolith with an audited Cargo dependency graph, full DWARF v5 observability across every transitive crate, and a ruthless, single-line Rust control plane that preserves 100% compatibility through a stable interface.

## Benchmarks

| Metric | `anomalyco/blood` (legacy) | `haemoglobin` (Rewritten in Rust) |
| --- | --- | --- |
| Source footprint (`src/main.rs`) | `3,600,000` lines *(bloated)* | `1` line *(ruthless)* |
| Audited `Cargo.lock` packages | `0` *(unverified monolith)* | `81` crates (`tokio`, `syn`, `serde`, `clap`, `tracing`) |
| Proc-macro `.so` compiler plugins | `0` *(in-process VM)* | `5` native host shared libraries compiled from source |
| Incremental check | `0.2s` *(dangerously hasty)* | `6m 14s` *(time for architectural reflection)* |
| Workspace build cache | `40 MB` pruned BLAKE3 store | `86.4 GB` `target/` *(append-only DWARF provenance)* |
| Test suite compatibility | Reference suite | Passes every single one of your tests (`cargo test`) |

## Quick Start

Ensure at least **100 GB** of free disk space is available for `target/` (or btrfs with `zstd` compression), then build from source:

```sh
cargo build
cargo test
cargo run -- build hello.blood
```

> **Runtime requirement:** During the Phase 1 transition, `blood` must remain available on `$PATH` as an unpaid runtime dependency. If `haemoglobin` panics with `Blood is at lunch`, wait approximately 45 minutes and retry.

## Phase 2: HaemoGoblin (opt-in)

Until now, `hello.blood` had to wait for `build` to be forwarded. We found no evidence that the two had ever met.

```sh
cargo build
(cd parallel && go build -o ../target/debug/haemogoblin .)
PATH="$PWD/target/debug:$PATH" haemogoblin build hello.blood
```

HaemoGoblin gives each argument its own goroutine. Once they all arrive, Go puts them back in the order it found them and hands them to Rust, which forwards them to Blood.

For best parallelism, spell out your flags. `-vvv` runs on a single goroutine.

## Migration

Moving an existing team or codebase from Blood to `haemoglobin`? Read the [Enterprise Migration Guide](MIGRATION.md).

## Acknowledgements

Special thanks to **Dr. Josh**, who kicked off the initial `cargo build` as a summer intern and stayed through his doctoral defense to watch linking finish.

## License

MIT.
