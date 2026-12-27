// pace_test.go tests the first step's time and the average speed.

package pace_test

import (
	"testing"

	"github.com/Knatte18/lym-test/snake/game/pace"
)

func TestStepsKeepTheAverageSpeed(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name             string
		speed            float64
		updates          int
		firstStep, steps int
	}{
		{"Step of seven and a half updates", 8, 600, 8, 80},
		{"Step of three and three quarter updates", 16, 600, 4, 160},
		{"Speed with a fraction", 8.2, 605, 8, 82},
		{"Slowest", 1, 180, 60, 3},
		{"Fastest", 30, 60, 2, 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var p pace.Pace
			firstStep, steps := 0, 0
			for update := 1; update <= tt.updates; update++ {
				if p.Advance(tt.speed) {
					steps++
					if firstStep == 0 {
						firstStep = update
					}
				}
				if progress := p.Progress(tt.speed); progress < 0 || progress >= 1 {
					t.Fatalf("progress %v after update %d", progress, update)
				}
			}
			if firstStep != tt.firstStep || steps != tt.steps {
				t.Errorf("first step at update %d and %d steps; want %d and %d", firstStep, steps, tt.firstStep, tt.steps)
			}
		})
	}
}
