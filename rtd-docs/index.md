# CrispArcade Puzzle Solvability & Cognitive Scoring Reference

`arcade-puzzles` is the zero-dependency MIT Go 1.22 library, Node CLI, and stdio MCP server powering **[CrispArcade](https://crisparcade.com/)** — a collection of 8 fast, zero-login **[Browser Micro-Games](https://crisparcade.com/)** built with native Canvas 2D, SVG, and procedural Web Audio.

## Live Games Powered by These Algorithms

- **[Stroop Color Test](https://crisparcade.com/stroop-test)**: 60-second ink-vs-word interference accuracy and median reaction time.
- **[Dual N-Back Online](https://crisparcade.com/dual-n-back)**: Adaptive 1–5 Back 3×3 spatial + spoken/captioned letter working-memory stream.
- **[Pipes Puzzle Online](https://crisparcade.com/pipes-puzzle)**: Spanning-tree pipe networks guaranteed to contain zero closed loops.
- **[15 Puzzle Online](https://crisparcade.com/15-puzzle)**: Parity-verified sliding boards with multi-tile row/column sliding and Manhattan distance lower bounds.
- **[Water Sort Puzzle](https://crisparcade.com/water-sort)**: BFS/DFS solver-verified color-tube deals across Easy, Medium, and Hard tiers.
- **[Tower of Hanoi Online](https://crisparcade.com/tower-of-hanoi)**: 3–8 disc boards benchmarked against the exact `2^n - 1` optimal move count.
- **[Draw a Perfect Circle](https://crisparcade.com/perfect-circle)** & **[Spacebar Clicker Test](https://crisparcade.com/spacebar-clicker)**: Sub-pixel radial deviation scoring and 1-second sliding peak CPS measurement.
- **[Daily 3-Game Arcade Run](https://crisparcade.com/daily-challenge)**: Shared deterministic UTC daily seed across three games.

## Quick Start

```bash
go get github.com/crisparcade/arcade-puzzles@v0.1.0
node cli.mjs hanoi 6
node cli.mjs daily-seed 2026-12-30
```
