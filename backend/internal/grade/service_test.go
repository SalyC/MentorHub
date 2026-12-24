package grade

import (
	"errors"
	"testing"
)

func TestValidateScore(t *testing.T) {
	tests := []struct {
		name     string
		score    int
		maxScore int
		wantErr  bool
	}{
		{name: "negative score", score: -1, maxScore: 100, wantErr: true},
		{name: "zero is allowed", score: 0, maxScore: 100},
		{name: "maximum is allowed", score: 100, maxScore: 100},
		{name: "above maximum", score: 101, maxScore: 100, wantErr: true},
		{name: "zero maximum", score: 0, maxScore: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateScore(tt.score, tt.maxScore)
			if tt.wantErr && !errors.Is(err, ErrInvalidScore) {
				t.Fatalf("ValidateScore() error = %v, want %v", err, ErrInvalidScore)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("ValidateScore() error = %v, want nil", err)
			}
		})
	}
}
