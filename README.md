# arcade-puzzles

Zero-dependency **Go 1.22 library**, **Node CLI**, and **stdio MCP server** implementing deterministic puzzle solvability checks, cognitive benchmark scoring, and UTC daily-seed hashing for **[CrispArcade](https://crisparcade.com/)**.

## Live Browser Micro-Games (No Login, No Downloads)

Every algorithm in this repository powers a fast, pure-browser game on **[CrispArcade (crisparcade.com)](https://crisparcade.com/)**:

| Game | Invariant / Formula | Live Play |
| :--- | :--- | :--- |
| **Stroop Color Test** | 60-second ink-vs-word interference accuracy & median RT | [Stroop Color Test](https://crisparcade.com/stroop-test) |
| **Dual N-Back** | Simultaneous 3×3 spatial + phonetic stream with adaptive 80% / 50% thresholds | [Dual N-Back Online](https://crisparcade.com/dual-n-back) |
| **Pipes Puzzle** | Spanning-tree board generation ensuring zero closed loops | [Pipes Puzzle Online](https://crisparcade.com/pipes-puzzle) |
| **Draw a Perfect Circle** | Radial standard deviation & angular sweep scoring (0–100%) | [Draw a Perfect Circle](https://crisparcade.com/perfect-circle) |
| **15 Puzzle** | Inversion-count + blank-row parity check & Manhattan distance | [15 Puzzle Online](https://crisparcade.com/15-puzzle) |
| **Spacebar Clicker** | Multi-duration average CPS & 1-second sliding peak burst window | [Spacebar Clicker Test](https://crisparcade.com/spacebar-clicker) |
| **Water Sort Puzzle** | Solver-verified color-tube deals across Easy / Medium / Hard | [Water Sort Puzzle](https://crisparcade.com/water-sort) |
| **Tower of Hanoi** | Exact optimal move benchmark (`2^n - 1`) for 3–8 discs | [Tower of Hanoi Online](https://crisparcade.com/tower-of-hanoi) |
| **Daily 3-Game Run** | Deterministic UTC calendar seed shared worldwide | [Daily 3-Game Arcade Run](https://crisparcade.com/daily-challenge) |

## Quick Usage

### Go 1.22

```bash
go get github.com/crisparcade/arcade-puzzles@v0.1.0
```

### Node CLI & Stdio MCP

```bash
node cli.mjs hanoi 6
node cli.mjs 15-puzzle 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,0
node cli.mjs daily-seed 2026-12-28
```

## Documentation & Ecosystem Links

- **Static Reference Site**: [crisparcade.github.io/arcade-puzzles](https://crisparcade.github.io/arcade-puzzles/)
- **Go Package Docs**: [pkg.go.dev/github.com/crisparcade/arcade-puzzles](https://pkg.go.dev/github.com/crisparcade/arcade-puzzles)
- **Package Security Analysis**: [socket.dev/go/package/github.com/crisparcade/arcade-puzzles](https://socket.dev/go/package/github.com/crisparcade/arcade-puzzles)
- **Technical Notes**: [Browser Micro-Game Solvability & Scoring Reference](https://telegra.ph/Browser-Micro-Game-Solvability-Scoring-Formulas--Daily-Seed-Reference-12-28)

- **Glama MCP Directory**: [glama.ai/mcp/servers/crisparcade/arcade-puzzles](https://glama.ai/mcp/servers/crisparcade/arcade-puzzles)
- **Website Launches**: [websitelaunches.com/site/crisparcade.com](https://websitelaunches.com/site/crisparcade.com)
- **Mataroa Engineering Post (Dofollow)**: [Deterministic Browser Micro-Games](https://crisparcadegames.mataroa.blog/blog/deterministic-browser-micro-games-15-puzzle-parity-spanning-tree-pipes-sub-pixel-circle-scoring/)
- **DEV.to Engineering Post**: [Building 8 Zero-Dependency Browser Micro-Games](https://dev.to/jian_hu/building-8-zero-dependency-browser-micro-games-15-puzzle-parity-spanning-tree-pipes-sub-pixel-ejd)

- **Indie Hackers Product Page**: [indiehackers.com/product/crisparcade](https://www.indiehackers.com/product/crisparcade)

## License

MIT — Copyright (c) 2026 [CrispArcade](https://crisparcade.com/).

## Documentation & Live Mirrors

- **Read the Docs**: https://arcade-puzzles.readthedocs.io/en/latest/
- **Browser Puzzle Lab Notes (Blogger)**: https://crisparcade-notes.blogspot.com/2026/12/deterministic-daily-seeds-and.html
