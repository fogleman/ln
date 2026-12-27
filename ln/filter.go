package ln

type Filter interface {
	Filter(v Vector) (Vector, bool)
}

type ClipFilter struct {
	Matrix Matrix
	Eye    Vector
	Scene  *Scene
}

var ClipBox = Box{Vector{-1, -1, -1}, Vector{1, 1, 1}}

func (f *ClipFilter) Filter(v Vector) (Vector, bool) {
	m := f.Matrix
	w := m.MulPositionW(v)
	if !ClipBox.Contains(w) {
		return w, false
	}

	eye := f.Eye
	if m.x30 == 0 && m.x31 == 0 && m.x32 == 0 {
		// With constant homogeneous W, visibility rays are parallel.
		// Move along the direction that keeps projected X and Y fixed,
		// stopping at the near plane (projected Z = -1).
		x := Vector{m.x00, m.x01, m.x02}
		y := Vector{m.x10, m.x11, m.x12}
		z := Vector{m.x20, m.x21, m.x22}
		direction := x.Cross(y)
		if dz := direction.Dot(z); dz != 0 {
			eye = v.Sub(direction.MulScalar((w.Z + 1) * m.x33 / dz))
			if eye == v {
				return w, true
			}
		}
	}
	return w, f.Scene.Visible(eye, v)
}
