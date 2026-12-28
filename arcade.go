// Package arcade provides zero-dependency deterministic puzzle solvability,
// cognitive benchmark scoring, and UTC daily-seed utilities published by
// CrispArcade (https://crisparcade.com/).
//
// Live interactive browser implementations of every algorithm in this package
// run without login or downloads at https://crisparcade.com/:
//
//   - Stroop Color Test: https://crisparcade.com/stroop-test
//   - Dual N-Back Online: https://crisparcade.com/dual-n-back
//   - Pipes Puzzle Online: https://crisparcade.com/pipes-puzzle
//   - Draw a Perfect Circle: https://crisparcade.com/perfect-circle
//   - 15 Puzzle Online: https://crisparcade.com/15-puzzle
//   - Spacebar Clicker Test: https://crisparcade.com/spacebar-clicker
//   - Water Sort Puzzle: https://crisparcade.com/water-sort
//   - Tower of Hanoi Online: https://crisparcade.com/tower-of-hanoi
//   - Daily 3-Game Arcade Run: https://crisparcade.com/daily-challenge
package arcade

import (
	"hash/fnv"
	"math"
)

// IsSlidingPuzzleSolvable reports whether a row-major size*size sliding tile
// board (using 0 for the empty slot) is mathematically solvable.
//
// For odd grid widths (3x3, 5x5), the inversion count must be even.
// For even grid widths (4x4 / classic 15 Puzzle), the sum of inversion count
// and 1-based blank row from the bottom must be odd.
func IsSlidingPuzzleSolvable(board []int, size int) bool {
	if size < 2 || len(board) != size*size {
		return false
	}
	inversions := 0
	blankIdx := -1
	for i := 0; i < len(board); i++ {
		if board[i] == 0 {
			blankIdx = i
			continue
		}
		for j := i + 1; j < len(board); j++ {
			if board[j] != 0 && board[i] > board[j] {
				inversions++
			}
		}
	}
	if blankIdx < 0 {
		return false
	}
	if size%2 == 1 {
		return inversions%2 == 0
	}
	blankRowFromBottom := size - (blankIdx / size)
	return (inversions+blankRowFromBottom)%2 == 1
}

// SlidingPuzzleManhattan returns the total Manhattan distance of all non-zero
// tiles from their solved goal positions (1..N-1 followed by 0).
func SlidingPuzzleManhattan(board []int, size int) int {
	if size < 2 || len(board) != size*size {
		return -1
	}
	dist := 0
	for idx, val := range board {
		if val <= 0 || val >= size*size {
			continue
		}
		goal := val - 1
		r1, c1 := idx/size, idx%size
		r2, c2 := goal/size, goal%size
		dr := r1 - r2
		if dr < 0 {
			dr = -dr
		}
		dc := c1 - c2
		if dc < 0 {
			dc = -dc
		}
		dist += dr + dc
	}
	return dist
}

// OptimalHanoiMoves returns the exact minimum number of legal moves (2^discs - 1)
// required to solve the classic 3-peg Tower of Hanoi for discs in [1, 62].
func OptimalHanoiMoves(discs int) uint64 {
	if discs < 1 || discs > 62 {
		return 0
	}
	return (uint64(1) << uint(discs)) - 1
}

// StroopSummary holds accuracy and throughput metrics for a timed Stroop session.
type StroopSummary struct {
	Correct     int
	Mistakes    int
	AccuracyPct float64
}

// ScoreStroop computes exact percentage accuracy rounded to one decimal place.
func ScoreStroop(correct, mistakes int) StroopSummary {
	if correct < 0 {
		correct = 0
	}
	if mistakes < 0 {
		mistakes = 0
	}
	total := correct + mistakes
	acc := 0.0
	if total > 0 {
		acc = math.Round((float64(correct)/float64(total))*1000) / 10
	}
	return StroopSummary{
		Correct:     correct,
		Mistakes:    mistakes,
		AccuracyPct: acc,
	}
}

// DualNBackRecommendation suggests the next difficulty step after a block.
type DualNBackRecommendation string

const (
	RecommendLevelUp   DualNBackRecommendation = "level_up"
	RecommendHold      DualNBackRecommendation = "hold"
	RecommendLevelDown DualNBackRecommendation = "level_down"
)

// ScoreDualNBack evaluates combined spatial + audio accuracy and returns the
// standard adaptive progression recommendation (>=80% up, <50% down).
func ScoreDualNBack(hits, falseAlarms, misses int) (accuracyPct float64, rec DualNBackRecommendation) {
	denom := hits + falseAlarms + misses
	if denom <= 0 {
		return 100.0, RecommendLevelUp
	}
	acc := math.Round((float64(hits)/float64(denom))*1000) / 10
	switch {
	case acc >= 80.0:
		return acc, RecommendLevelUp
	case acc < 50.0:
		return acc, RecommendLevelDown
	default:
		return acc, RecommendHold
	}
}

// ComputeSpacebarCPS computes average clicks-per-second and maximum hits inside
// any sliding 1000ms window from ascending press timestamps in milliseconds.
func ComputeSpacebarCPS(timestampsMs []float64, durationSec float64) (avgCPS float64, peakBurst int) {
	if durationSec <= 0 || len(timestampsMs) == 0 {
		return 0, 0
	}
	avgCPS = math.Round((float64(len(timestampsMs))/durationSec)*100) / 100
	left := 0
	for right := 0; right < len(timestampsMs); right++ {
		for timestampsMs[right]-timestampsMs[left] > 1000 {
			left++
		}
		if w := right - left + 1; w > peakBurst {
			peakBurst = w
		}
	}
	return avgCPS, peakBurst
}

// Point2D represents a 2D canvas coordinate in CSS pixels.
type Point2D struct {
	X float64
	Y float64
}

// EvaluateCircleScore grades a closed freehand loop around center on a 0-100
// radial precision scale based on normalized radial standard deviation.
func EvaluateCircleScore(points []Point2D, center Point2D) float64 {
	if len(points) < 12 {
		return 0
	}
	radii := make([]float64, len(points))
	sum := 0.0
	for i, p := range points {
		r := math.Hypot(p.X-center.X, p.Y-center.Y)
		radii[i] = r
		sum += r
	}
	mean := sum / float64(len(radii))
	if mean < 15 {
		return 0
	}
	varSq := 0.0
	for _, r := range radii {
		d := r - mean
		varSq += d * d
	}
	relStd := math.Sqrt(varSq/float64(len(radii))) / mean
	score := math.Max(0, math.Min(100, (1-relStd*2.2)*100))
	return math.Round(score*10) / 10
}

// DailySeedForDate derives a deterministic 32-bit FNV-1a seed from an ISO UTC
// date string (e.g. "2026-12-28") so every player gets the same daily board.
func DailySeedForDate(isoDate string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte("crisparcade:" + isoDate))
	return h.Sum32()
}
