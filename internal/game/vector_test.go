package game

import (
	"math"
	"testing"
)

func TestVec2Add(t *testing.T) {
	tests := []struct {
		name  string
		v     Vec2
		other Vec2
		want  Vec2
	}{
		{
			name:  "positive values",
			v:     Vec2{X: 2, Y: 3},
			other: Vec2{X: 4, Y: 5},
			want:  Vec2{X: 6, Y: 8},
		},
		{
			name:  "negative values",
			v:     Vec2{X: -2, Y: 3},
			other: Vec2{X: 4, Y: -5},
			want:  Vec2{X: 2, Y: -2},
		},
		{
			name:  "zero vector",
			v:     Vec2{X: 0, Y: 0},
			other: Vec2{X: 4, Y: -5},
			want:  Vec2{X: 4, Y: -5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.v.Add(tt.other)
			if got != tt.want {
				t.Errorf("Add() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestVec2Scale(t *testing.T) {
	tests := []struct {
		name   string
		vector Vec2
		factor float64
		want   Vec2
	}{
		{name: "positive factor", vector: Vec2{X: 2, Y: -3}, factor: 2, want: Vec2{X: 4, Y: -6}},
		{name: "negative factor", vector: Vec2{X: 2, Y: -3}, factor: -2, want: Vec2{X: -4, Y: 6}},
		{name: "zero factor", vector: Vec2{X: 2, Y: -3}, factor: 0, want: Vec2{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.vector.Scale(tt.factor); got != tt.want {
				t.Errorf("Scale() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestVec2LengthSquared(t *testing.T) {
	tests := []struct {
		name   string
		vector Vec2
		want   float64
	}{
		{name: "three four vector", vector: Vec2{X: 3, Y: 4}, want: 25},
		{name: "negative components", vector: Vec2{X: -3, Y: -4}, want: 25},
		{name: "zero vector", vector: Vec2{}, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.vector.LengthSquared(); got != tt.want {
				t.Errorf("LengthSquared() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVec2Length(t *testing.T) {
	tests := []struct {
		name   string
		vector Vec2
		want   float64
	}{
		{name: "three four vector", vector: Vec2{X: 3, Y: 4}, want: 5},
		{name: "zero vector", vector: Vec2{}, want: 0},
		{name: "unit diagonal", vector: Vec2{X: 1, Y: 1}, want: math.Sqrt2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.vector.Length(); math.Abs(got-tt.want) > 1e-12 {
				t.Errorf("Length() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVec2Normalize(t *testing.T) {
	tests := []struct {
		name   string
		vector Vec2
		want   Vec2
	}{
		{name: "three four vector", vector: Vec2{X: 3, Y: 4}, want: Vec2{X: 0.6, Y: 0.8}},
		{name: "negative components", vector: Vec2{X: -3, Y: 4}, want: Vec2{X: -0.6, Y: 0.8}},
		{name: "zero vector", vector: Vec2{}, want: Vec2{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.vector.Normalize()
			if math.Abs(got.X-tt.want.X) > 1e-12 || math.Abs(got.Y-tt.want.Y) > 1e-12 {
				t.Errorf("Normalize() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
