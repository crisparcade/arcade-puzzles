#!/usr/bin/env node
// Zero-dependency CLI companion for https://crisparcade.com/
const [cmd, ...args] = process.argv.slice(2);

export function isSlidingSolvable(board, size) {
  if (size < 2 || board.length !== size * size) return false;
  let inv = 0;
  const blankIdx = board.indexOf(0);
  if (blankIdx < 0) return false;
  for (let i = 0; i < board.length; i++) {
    if (board[i] === 0) continue;
    for (let j = i + 1; j < board.length; j++) {
      if (board[j] !== 0 && board[i] > board[j]) inv++;
    }
  }
  if (size % 2 === 1) return inv % 2 === 0;
  const rowFromBottom = size - Math.floor(blankIdx / size);
  return (inv + rowFromBottom) % 2 === 1;
}

export function optimalHanoi(discs) {
  const n = Number(discs);
  if (!Number.isInteger(n) || n < 1 || n > 52) return 0;
  return 2 ** n - 1;
}

export function dailySeed(isoDate) {
  let hash = 2166136261;
  const input = `crisparcade:${isoDate}`;
  for (let i = 0; i < input.length; i++) {
    hash ^= input.charCodeAt(i);
    hash = Math.imul(hash, 16777619) >>> 0;
  }
  return hash >>> 0;
}

if (import.meta.url === `file://${process.argv[1]}`) {
  if (cmd === 'hanoi') {
    const discs = Number(args[0] ?? 5);
    console.log(JSON.stringify({ discs, optimalMoves: optimalHanoi(discs), play: 'https://crisparcade.com/tower-of-hanoi' }));
  } else if (cmd === '15-puzzle') {
    const board = (args[0] ?? '1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,0').split(',').map(Number);
    const size = Math.round(Math.sqrt(board.length));
    console.log(JSON.stringify({ size, solvable: isSlidingSolvable(board, size), play: 'https://crisparcade.com/15-puzzle' }));
  } else if (cmd === 'daily-seed') {
    const date = args[0] ?? new Date().toISOString().slice(0, 10);
    console.log(JSON.stringify({ date, seed: dailySeed(date), play: 'https://crisparcade.com/daily-challenge' }));
  } else {
    console.log('Usage: arcade-puzzles <hanoi [discs] | 15-puzzle [csv] | daily-seed [YYYY-MM-DD]>');
    console.log('Live browser games: https://crisparcade.com/');
  }
}
