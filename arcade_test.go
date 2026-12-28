package arcade

import (
	"math"
	"testing"
)

func TestSlidingPuzzleSolvabilityAndManhattan(t *testing.T) {
	solved := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 0}
	if !IsSlidingPuzzleSolvable(solved, 4) {
		t.Fatal("expected solved 15-puzzle to be solvable")
	}
	if got := SlidingPuzzleManhattan(solved, 4); got != 0 {
		t.Fatalf("expected manhattan 0, got %d", got)
	}
	unsolvable := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 14, 0}
	if IsSlidingPuzzleSolvable(unsolvable, 4) {
		t.Fatal("expected swapped 14/15 board to be unsolvable")
	}
}

func TestOptimalHanoiMoves(t *testing.T) {
	if got := OptimalHanoiMoves(5); got != 31 {
		t.Fatalf("expected 31 moves for 5 discs, got %d", got)
	}
}

func TestScoringAndCircle(t *testing.T) {
	s := ScoreStroop(18, 2)
	if s.AccuracyPct != 90.0 {
		t.Fatalf("expected 90.0, got %v", s.AccuracyPct)
	}
	acc, rec := ScoreDualNBack(16, 1, 1)
	if acc < 80 || rec != RecommendLevelUp {
		t.Fatalf("expected level_up, got %v (%s)", acc, rec)
	}
	avg, peak := ComputeSpacebarCPS([]float64{0, 150, 300, 450, 600, 1800}, 5)
	if avg != 1.2 || peak != 5 {
		t.Fatalf("unexpected CPS: avg=%v peak=%d", avg, peak)
	}
	pts := make([]Point2D, 0, 72)
	for i := 0; i < 72; i++ {
		a := float64(i) * 2 * math.Pi / 72
		pts = append(pts, Point2D{X: 200 + math.Cos(a)*100, Y: 200 + math.Sin(a)*100})
	}
	if got := EvaluateCircleScore(pts, Point2D{X: 200, Y: 200}); got < 99.5 {
		t.Fatalf("expected near-100 circle score, got %v", got)
	}
	if DailySeedForDate("2026-12-28") == 0 {
		t.Fatal("expected non-zero daily seed")
	}
}
