package ln

import (
	"math"
	"testing"
)

func TestParallelBoxRays(t *testing.T) {
	cube := NewCube(Vector{0, 0, 0}, Vector{1, 1, 1})
	tree := NewTree([]Shape{cube})
	tests := []struct {
		name      string
		ray       Ray
		near, far float64
		hit       float64
	}{
		{"face", Ray{Vector{0, 0.5, -1}, Vector{0, 0, 1}}, 1, 2, 1},
		{"edge", Ray{Vector{1, 2, 0}, Vector{math.Copysign(0, -1), -1, 0}}, 1, 2, 1},
		{"inside", Ray{Vector{0.25, 1, 0.5}, Vector{1, 0, 0}}, -0.25, 0.75, 0.75},
		{"outside", Ray{Vector{2, 0.5, -1}, Vector{0, 0, 1}}, math.Inf(1), math.Inf(-1), INF},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			near, far := cube.Box.Intersect(test.ray)
			if test.hit == INF {
				if !(near > far) {
					t.Errorf("box interval = (%g, %g), want a miss", near, far)
				}
			} else if near != test.near || far != test.far {
				t.Errorf("box interval = (%g, %g), want (%g, %g)", near, far, test.near, test.far)
			}
			if h := tree.Intersect(test.ray); h.T != test.hit {
				t.Errorf("intersection distance = %g, want %g", h.T, test.hit)
			}
		})
	}
}
