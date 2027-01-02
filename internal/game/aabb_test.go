package game

import "testing"

func TestAABBContains(t *testing.T) {
	tests := []struct {
		name  string
		box   AABB
		point Vec2
		want  bool
	}{
		{
			name:  "point inside",
			box:   AABB{Min: Vec2{X: 1, Y: 2}, Max: Vec2{X: 5, Y: 6}},
			point: Vec2{X: 3, Y: 4},
			want:  true,
		},
		{
			name:  "point on edge",
			box:   AABB{Min: Vec2{X: 1, Y: 2}, Max: Vec2{X: 5, Y: 6}},
			point: Vec2{X: 1, Y: 6},
			want:  true,
		},
		{
			name:  "point outside",
			box:   AABB{Min: Vec2{X: 1, Y: 2}, Max: Vec2{X: 5, Y: 6}},
			point: Vec2{X: 5.1, Y: 4},
			want:  false,
		},
		{
			name:  "reversed x bounds",
			box:   AABB{Min: Vec2{X: 5, Y: 2}, Max: Vec2{X: 1, Y: 6}},
			point: Vec2{X: 3, Y: 4},
			want:  false,
		},
		{
			name:  "reversed y bounds",
			box:   AABB{Min: Vec2{X: 1, Y: 6}, Max: Vec2{X: 5, Y: 2}},
			point: Vec2{X: 3, Y: 4},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.box.Contains(tt.point); got != tt.want {
				t.Errorf("Contains(%+v) = %t, want %t", tt.point, got, tt.want)
			}
		})
	}
}
