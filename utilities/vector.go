package utilities

import "math"

/* Vec2f32 represents a x, y vector with float32 components*/
type Vec2f32 struct {
	X, Y float32
}

type Vec2i32 struct {
	X, Y int32
}

// Magnitude returns a vector magnitude
func (v Vec2f32) Magnitude() float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y)))
}

// Rotate rotates a vector around it's origin by w radiant
func (v Vec2f32) Rotate(w float32) Vec2f32 {
	a := float64(w)
	c := float32(math.Cos(a))
	s := float32(math.Sin(a))

	return Vec2f32{v.X*c - v.Y*s, v.X*s + v.Y*c}
}

// Add adds vectors a, b
func Add(a, b Vec2f32) Vec2f32 {
	return Vec2f32{a.X + b.X, a.Y + b.Y}
}

// Subtract subtracts vectors a, b
func Sub(a, b Vec2f32) Vec2f32 {
	return Vec2f32{a.X - b.X, a.Y - b.Y}
}

// DotProduct computes the dot product between vector a, b
func DotProduct(a, b Vec2f32) float32 {
	return a.X*b.X + a.Y*b.Y
}
