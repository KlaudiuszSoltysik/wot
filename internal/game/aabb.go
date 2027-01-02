package game

type AABB struct {
	Min Vec2
	Max Vec2
}

func (box AABB) Contains(point Vec2) bool {
	if box.Min.X > box.Max.X || box.Min.Y > box.Max.Y {
		return false
	}

	return point.X >= box.Min.X && point.X <= box.Max.X && point.Y >= box.Min.Y && point.Y <= box.Max.Y
}
