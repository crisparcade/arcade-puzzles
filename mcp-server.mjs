#!/usr/bin/env node
// Minimal zero-dependency stdio MCP server for CrispArcade puzzle & cognitive calculators.
import readline from 'node:readline';
import { dailySeed, isSlidingSolvable, optimalHanoi } from './cli.mjs';

const TOOLS = [
  {
    name: 'verify_15_puzzle',
    description: 'Verify whether a row-major sliding puzzle grid (0 = blank) is mathematically solvable.',
    inputSchema: {
      type: 'object',
      properties: {
        board: { type: 'array', items: { type: 'integer' } },
        size: { type: 'integer', minimum: 2, maximum: 6 },
      },
      required: ['board', 'size'],
    },
  },
  {
    name: 'optimal_hanoi_moves',
    description: 'Return the exact minimum number of moves (2^n - 1) for Tower of Hanoi.',
    inputSchema: {
      type: 'object',
      properties: { discs: { type: 'integer', minimum: 1, maximum: 52 } },
      required: ['discs'],
    },
  },
  {
    name: 'daily_arcade_seed',
    description: 'Compute the deterministic UTC calendar seed used by the CrispArcade Daily 3-Game Run.',
    inputSchema: {
      type: 'object',
      properties: { isoDate: { type: 'string', description: 'YYYY-MM-DD UTC date' } },
      required: ['isoDate'],
    },
  },
];

function respond(id, result) {
  process.stdout.write(`${JSON.stringify({ jsonrpc: '2.0', id, result })}\n`);
}

const rl = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });
rl.on('line', (line) => {
  if (!line.trim()) return;
  let req;
  try {
    req = JSON.parse(line);
  } catch {
    return;
  }
  if (req.method === 'initialize') {
    respond(req.id, {
      protocolVersion: '2024-11-05',
      capabilities: { tools: {} },
      serverInfo: { name: 'crisparcade-arcade-puzzles', version: '0.1.0' },
    });
  } else if (req.method === 'tools/list') {
    respond(req.id, { tools: TOOLS });
  } else if (req.method === 'tools/call') {
    const { name, arguments: args = {} } = req.params ?? {};
    let payload;
    if (name === 'verify_15_puzzle') {
      payload = { solvable: isSlidingSolvable(args.board ?? [], Number(args.size)), url: 'https://crisparcade.com/15-puzzle' };
    } else if (name === 'optimal_hanoi_moves') {
      payload = { discs: Number(args.discs), optimalMoves: optimalHanoi(args.discs), url: 'https://crisparcade.com/tower-of-hanoi' };
    } else if (name === 'daily_arcade_seed') {
      payload = { isoDate: String(args.isoDate), seed: dailySeed(String(args.isoDate)), url: 'https://crisparcade.com/daily-challenge' };
    } else {
      payload = { error: `Unknown tool: ${name}` };
    }
    respond(req.id, { content: [{ type: 'text', text: JSON.stringify(payload) }] });
  }
});
