package utilities

import "math"

type Number interface {
	int32 | float32
}

type Vec2[T Number] struct {
	X, Y T
}

// Vec2f32 represents an x, y vector with float32 components
type Vec2f32 = Vec2[float32]

// Vec2i32 represents an x, y vector with int32 components
type Vec2i32 = Vec2[int32]

// Magnitude returns a vector magnitude
func (v Vec2[T]) Magnitude() float32 {
	return float32(math.Sqrt(float64(v.X*v.X + v.Y*v.Y)))
}

// Rotate rotates a vector around its origin by w radiant.
func (v Vec2[T]) Rotate(w float32) Vec2[float32] {
	a := float64(w)
	c := float32(math.Cos(a))
	s := float32(math.Sin(a))
	x := float32(v.X)
	y := float32(v.Y)
	return Vec2f32{x*c - y*s, x*s + y*c}
}

// ScalarMult multiplies vector v with lambda
func (v Vec2[T]) ScalarMult(w T) Vec2[T] {
	return Vec2[T]{v.X * w, v.Y * w}
}

// ScalarDiv divides vector v with lambda
func (v Vec2[T]) ScalarDiv(w T) Vec2[T] {
	return Vec2[T]{v.X / w, v.Y / w}
}

// Add adds vectors a, b
func Add[T Number](a, b Vec2[T]) Vec2[T] {
	return Vec2[T]{a.X + b.X, a.Y + b.Y}
}

// Sub subtracts vectors a, b
func Sub[T Number](a, b Vec2[T]) Vec2[T] {
	return Vec2[T]{a.X - b.X, a.Y - b.Y}
}

// CMult performs component wise multiplication between vectors a, b
func CMult[T Number](a, b Vec2[T]) Vec2[T] {
	return Vec2[T]{a.X * b.X, a.Y * b.Y}
}

// CDiv performs component wise division between vectors a, b
func CDiv[T Number](a, b Vec2[T]) Vec2[T] {
	return Vec2[T]{a.X / b.X, a.Y / b.Y}
}

// DotProduct computes the dot product between vector a, b
func DotProduct[T Number](a, b Vec2[T]) T {
	return a.X*b.X + a.Y*b.Y
}

// V2f32toV2i32 casts a Vec2f32 to a Vec2i32
func V2f32toV2i32(in Vec2f32) Vec2i32 {
	return Vec2i32{int32(in.X), int32(in.Y)}
}
