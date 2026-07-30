# Gobra verification harness — `execute/` & `commit/`

Formal verification of security-critical arithmetic / memory-safety / termination properties in the
CCIP `execute/` and `commit/` OCR3 plugins, using [Gobra](https://github.com/viperproject/gobra)
(ETH Zurich; Viper/Silicon + Z3).

## Why models instead of verifying the packages directly?

Gobra supports a *subset* of Go. The real `execute/` and `commit/` packages use generics, maps,
closures, goroutines, third-party libraries and external `ccipocr3` types that are outside that
subset, so they cannot be fed to Gobra as-is. Instead, each `models/*.gobra` file re-implements a
specific security-critical algorithm **faithfully** (same control flow / arithmetic) in the Gobra
subset, annotated with contracts. We run Gobra with **integer-overflow checking enabled**
(`--overflow`) and use verification failures + counterexamples to surface bugs, then confirm each
finding against the real code with an additive Go test (see `*_test.go` PoCs in the affected
packages).

Every model documents, in comments, the exact source function it mirrors and the EXPECTED Gobra
result. A common idiom is a `...Unsafe` function (faithful repro → Gobra reports the bug) paired
with a `...Guarded` function (adds the precondition the caller must establish → verifies), which
pinpoints the missing guard.

## Toolchain (pinned)

- Gobra: built from source at commit `f9c2989c` (viperproject/gobra master), `sbt assembly`.
- Z3: 4.8.7 (64-bit).
- Java: OpenJDK 21. sbt 1.10.7.

The build artifacts live outside the repo (not committed):
- `gobra.jar`: `$HOME/gobra-tools/gobra/target/scala-2.13/gobra.jar`
- `z3`:        `$HOME/gobra-tools/z3-4.8.7-x64-ubuntu-16.04/bin/z3`

## Running

```bash
export GOBRA_JAR=$HOME/gobra-tools/gobra/target/scala-2.13/gobra.jar
export Z3_EXE=$HOME/gobra-tools/z3-4.8.7-x64-ubuntu-16.04/bin/z3
./run_gobra.sh                      # verify all models/, logs -> logs/<name>.log
./run_gobra.sh models/foo.gobra     # verify a single model
```

## Layout

- `models/` — annotated Gobra models, one file per theme (mapping workstreams WS-01..WS-40).
- `logs/`   — captured Gobra output per model (evidence).
- `run_gobra.sh` — runner wrapper.

Findings are written up in `/opt/cursor/artifacts/GOBRA_VERIFICATION_REPORT.md`.
