package ln

import "testing"

func TestClipFilterVisibility(t *testing.T) {
	eye := Vector{3, 4, 6}
	view := LookAt(eye, Vector{3, 4, 0}, Vector{0, 1, 0})
	ortho := view.Orthographic(-2, 2, -2, 2, 1, 10)
	perspective := view.Perspective(60, 1, 1, 10)
	point := Vector{4, 4, 0}

	// Halfway to the eye, the parallel ray is at x=4 and the
	// perspective ray is at x=3.5.
	for _, tc := range []struct {
		center      Vector
		ortho       bool
		perspective bool
	}{
		{Vector{4, 4, 3}, false, true},
		{Vector{3.5, 4, 3}, true, false},
		{Vector{4, 4, 5.6}, true, true}, // beyond the near plane
	} {
		scene := &Scene{}
		scene.Add(NewSphere(tc.center, 0.2))
		scene.Compile()
		parallel := &ClipFilter{ortho, eye, scene}
		if _, ok := parallel.Filter(point); ok != tc.ortho {
			t.Errorf("orthographic visibility with sphere at %v = %v, want %v", tc.center, ok, tc.ortho)
		}
		pinhole := &ClipFilter{perspective, eye, scene}
		if _, ok := pinhole.Filter(point); ok != tc.perspective {
			t.Errorf("perspective visibility with sphere at %v = %v, want %v", tc.center, ok, tc.perspective)
		}
	}
}
