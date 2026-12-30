# Guaranteed-Solvable Logic Puzzle Invariants

Unwinnable random deals ruin browser puzzle sessions. Every logic game on **[CrispArcade](https://crisparcade.com/)** enforces a mathematical solvability invariant prior to board render:

1. **15 Puzzle Parity**: On an even-width `4×4` grid, a board is solvable iff `inversions + blank_row_from_bottom` is odd. Check or play live on **[15 Puzzle Online](https://crisparcade.com/15-puzzle)**.
2. **Pipes Spanning Tree**: Boards are grown as spanning trees (`E = V - 1`) before scrambling tile rotations, guaranteeing connectivity without closed cycles on **[Pipes Puzzle Online](https://crisparcade.com/pipes-puzzle)**.
3. **Tower of Hanoi Lower Bound**: Exact minimum move count `2^n - 1` tracks move efficiency from 3 to 8 discs on **[Tower of Hanoi Online](https://crisparcade.com/tower-of-hanoi)** alongside solver-checked deals on **[Water Sort Puzzle](https://crisparcade.com/water-sort)**.
