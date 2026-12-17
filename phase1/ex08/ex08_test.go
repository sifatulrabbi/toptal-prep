package ex08

import "testing"

var expected = `Standup: 2026-03-14 09:30 -> 2026-03-14 09:45 (Saturday)
Design review: 2026-03-14 11:00 -> 2026-03-14 12:30 (Saturday)
Deploy window: 2026-03-14 23:15 -> 2026-03-15 01:15 (Saturday)
Retro: 2026-03-16 16:00 -> 2026-03-16 16:45 (Monday)
Planning: 2026-03-17 10:00 -> 2026-03-17 12:15 (Tuesday)
total: 6h45m0s
longest: Planning (2h15m0s)`

func TestSolve(t *testing.T) {
	output := solve("../../data/events.json")
	if output != expected {
		t.Fatalf("Expected:\n%q\nGot:\n%q\n", expected, output)
	}
}
