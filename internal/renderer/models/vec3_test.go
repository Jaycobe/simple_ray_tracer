package models

import (
	"math"
	"testing"
)

const epsilon = 1e-9

func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < epsilon
}

func vecApproxEqual(a, b Vec3) bool {
	return approxEqual(a.X, b.X) && approxEqual(a.Y, b.Y) && approxEqual(a.Z, b.Z)
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		v, o Vec3
		want Vec3
	}{
		{"positive", Vec3{1, 2, 3}, Vec3{4, 5, 6}, Vec3{5, 7, 9}},
		{"negative", Vec3{1, 2, 3}, Vec3{-1, -2, -3}, Vec3{0, 0, 0}},
		{"zero identity", Vec3{1.5, -2.5, 3.5}, Vec3{}, Vec3{1.5, -2.5, 3.5}},
		{"fractional", Vec3{0.1, 0.2, 0.3}, Vec3{0.2, 0.3, 0.4}, Vec3{0.3, 0.5, 0.7}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Add(tt.o); !vecApproxEqual(got, tt.want) {
				t.Errorf("%v.Add(%v) = %v, want %v", tt.v, tt.o, got, tt.want)
			}
		})
	}
}

func TestAddIsCommutative(t *testing.T) {
	a, b := Vec3{1.5, -2.25, 3.75}, Vec3{-0.5, 4, 2}
	if !vecApproxEqual(a.Add(b), b.Add(a)) {
		t.Errorf("Add not commutative: %v vs %v", a.Add(b), b.Add(a))
	}
}

func TestSub(t *testing.T) {
	tests := []struct {
		name string
		v, o Vec3
		want Vec3
	}{
		{"positive", Vec3{4, 5, 6}, Vec3{1, 2, 3}, Vec3{3, 3, 3}},
		{"self is zero", Vec3{1, 2, 3}, Vec3{1, 2, 3}, Vec3{0, 0, 0}},
		{"zero identity", Vec3{1, 2, 3}, Vec3{}, Vec3{1, 2, 3}},
		{"crossing zero", Vec3{1, 2, 3}, Vec3{2, 4, 6}, Vec3{-1, -2, -3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Sub(tt.o); !vecApproxEqual(got, tt.want) {
				t.Errorf("%v.Sub(%v) = %v, want %v", tt.v, tt.o, got, tt.want)
			}
		})
	}
}

func TestSubIsAddNeg(t *testing.T) {
	a, b := Vec3{1.5, -2.25, 3.75}, Vec3{-0.5, 4, 2}
	if !vecApproxEqual(a.Sub(b), a.Add(b.Neg())) {
		t.Errorf("a.Sub(b) = %v, want a.Add(b.Neg()) = %v", a.Sub(b), a.Add(b.Neg()))
	}
}

func TestNeg(t *testing.T) {
	tests := []struct {
		name string
		v    Vec3
		want Vec3
	}{
		{"mixed signs", Vec3{1, -2, 3}, Vec3{-1, 2, -3}},
		{"zero", Vec3{}, Vec3{0, 0, 0}},
		{"all negative", Vec3{-1, -2, -3}, Vec3{1, 2, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Neg(); !vecApproxEqual(got, tt.want) {
				t.Errorf("%v.Neg() = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

func TestNegIsInvolution(t *testing.T) {
	v := Vec3{1.5, -2.25, 3.75}
	if !vecApproxEqual(v.Neg().Neg(), v) {
		t.Errorf("v.Neg().Neg() = %v, want %v", v.Neg().Neg(), v)
	}
}

// TestMult covers component-wise (Hadamard) multiplication, not dot or cross.
func TestMult(t *testing.T) {
	tests := []struct {
		name string
		v, o Vec3
		want Vec3
	}{
		{"positive", Vec3{1, 2, 3}, Vec3{4, 5, 6}, Vec3{4, 10, 18}},
		{"ones identity", Vec3{1.5, -2.5, 3.5}, Vec3{1, 1, 1}, Vec3{1.5, -2.5, 3.5}},
		{"zero annihilates", Vec3{1, 2, 3}, Vec3{}, Vec3{0, 0, 0}},
		{"sign flip", Vec3{1, -2, 3}, Vec3{-1, -1, -1}, Vec3{-1, 2, -3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Mult(tt.o); !vecApproxEqual(got, tt.want) {
				t.Errorf("%v.Mult(%v) = %v, want %v", tt.v, tt.o, got, tt.want)
			}
		})
	}
}

func TestScale(t *testing.T) {
	tests := []struct {
		name string
		v    Vec3
		k    float64
		want Vec3
	}{
		{"double", Vec3{1, 2, 3}, 2, Vec3{2, 4, 6}},
		{"identity", Vec3{1, 2, 3}, 1, Vec3{1, 2, 3}},
		{"zero", Vec3{1, 2, 3}, 0, Vec3{0, 0, 0}},
		{"negative flips", Vec3{1, 2, 3}, -1, Vec3{-1, -2, -3}},
		{"halve", Vec3{1, 2, 3}, 0.5, Vec3{0.5, 1, 1.5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Scale(tt.k); !vecApproxEqual(got, tt.want) {
				t.Errorf("%v.Scale(%v) = %v, want %v", tt.v, tt.k, got, tt.want)
			}
		})
	}
}

func TestScaleNegOneIsNeg(t *testing.T) {
	v := Vec3{1.5, -2.25, 3.75}
	if !vecApproxEqual(v.Scale(-1), v.Neg()) {
		t.Errorf("v.Scale(-1) = %v, want v.Neg() = %v", v.Scale(-1), v.Neg())
	}
}

func TestDot(t *testing.T) {
	tests := []struct {
		name string
		v, o Vec3
		want float64
	}{
		{"positive", Vec3{1, 2, 3}, Vec3{4, 5, 6}, 32}, // 4 + 10 + 18
		{"perpendicular X,Y", Vec3{1, 0, 0}, Vec3{0, 1, 0}, 0},
		{"perpendicular Y,Z", Vec3{0, 1, 0}, Vec3{0, 0, 1}, 0},
		{"perpendicular X,Z", Vec3{1, 0, 0}, Vec3{0, 0, 1}, 0},
		{"opposite unit vectors", Vec3{1, 0, 0}, Vec3{-1, 0, 0}, -1},
		{"unit with itself", Vec3{1, 0, 0}, Vec3{1, 0, 0}, 1},
		{"zero", Vec3{1, 2, 3}, Vec3{}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Dot(tt.o); !approxEqual(got, tt.want) {
				t.Errorf("%v.Dot(%v) = %v, want %v", tt.v, tt.o, got, tt.want)
			}
		})
	}
}

func TestDotIsCommutative(t *testing.T) {
	a, b := Vec3{1.5, -2.25, 3.75}, Vec3{-0.5, 4, 2}
	if !approxEqual(a.Dot(b), b.Dot(a)) {
		t.Errorf("Dot not commutative: %v vs %v", a.Dot(b), b.Dot(a))
	}
}

// TestDotSelfIsLengthSquared locks in the identity the ray-sphere quadratic
// relies on: the `a` coefficient is D.Dot(D), which must equal D.LengthSquared().
func TestDotSelfIsLengthSquared(t *testing.T) {
	v := Vec3{1.5, -2.25, 3.75}
	if !approxEqual(v.Dot(v), v.LengthSquared()) {
		t.Errorf("v.Dot(v) = %v, want v.LengthSquared() = %v", v.Dot(v), v.LengthSquared())
	}
}

func TestLengthSquared(t *testing.T) {
	tests := []struct {
		name string
		v    Vec3
		want float64
	}{
		{"1,2,3", Vec3{1, 2, 3}, 14}, // 1 + 4 + 9
		{"3,4,0", Vec3{3, 4, 0}, 25},
		{"zero", Vec3{}, 0},
		{"negatives square positive", Vec3{-1, -2, -3}, 14},
		{"unit X", Vec3{1, 0, 0}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.LengthSquared(); !approxEqual(got, tt.want) {
				t.Errorf("%v.LengthSquared() = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

func TestLength(t *testing.T) {
	tests := []struct {
		name string
		v    Vec3
		want float64
	}{
		{"3-4-5 triangle", Vec3{3, 4, 0}, 5},
		{"1-2-2 gives 3", Vec3{1, 2, 2}, 3},
		{"zero", Vec3{}, 0},
		{"unit X", Vec3{1, 0, 0}, 1},
		{"unit Y", Vec3{0, 1, 0}, 1},
		{"unit Z", Vec3{0, 0, 1}, 1},
		{"negative same as positive", Vec3{-3, -4, 0}, 5},
		{"1,1,1", Vec3{1, 1, 1}, math.Sqrt(3)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Length(); !approxEqual(got, tt.want) {
				t.Errorf("%v.Length() = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

func TestLengthScalesLinearly(t *testing.T) {
	v := Vec3{1, 2, 2} // length 3
	if got, want := v.Scale(3).Length(), 9.0; !approxEqual(got, want) {
		t.Errorf("v.Scale(3).Length() = %v, want %v", got, want)
	}
	// Scaling by a negative must not produce a negative length.
	if got, want := v.Scale(-2).Length(), 6.0; !approxEqual(got, want) {
		t.Errorf("v.Scale(-2).Length() = %v, want %v", got, want)
	}
}

func TestNormalize(t *testing.T) {
	tests := []struct {
		name string
		v    Vec3
		want Vec3
	}{
		{"3-4-5", Vec3{3, 4, 0}, Vec3{0.6, 0.8, 0}},
		{"already unit", Vec3{1, 0, 0}, Vec3{1, 0, 0}},
		{"negative axis", Vec3{0, 0, -5}, Vec3{0, 0, -1}},
		{"1-2-2", Vec3{1, 2, 2}, Vec3{1.0 / 3.0, 2.0 / 3.0, 2.0 / 3.0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Normalize(); !vecApproxEqual(got, tt.want) {
				t.Errorf("%v.Normalize() = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

// TestNormalizeProducesUnitLength is the property that actually matters:
// whatever goes in, length 1 comes out.
func TestNormalizeProducesUnitLength(t *testing.T) {
	vectors := []Vec3{
		{1, 2, 3},
		{-4, 5, -6},
		{0.001, 0.002, 0.003},
		{1000, 2000, 3000},
		{1, 0, 0},
	}

	for _, v := range vectors {
		if got := v.Normalize().Length(); !approxEqual(got, 1) {
			t.Errorf("%v.Normalize().Length() = %v, want 1", v, got)
		}
	}
}

// TestNormalizePreservesDirection catches a sign error or component swap that
// unit-length alone would not: scaling the unit vector back up by the original
// length must reproduce the input.
func TestNormalizePreservesDirection(t *testing.T) {
	v := Vec3{1.5, -2.25, 3.75}
	if got := v.Normalize().Scale(v.Length()); !vecApproxEqual(got, v) {
		t.Errorf("v.Normalize().Scale(v.Length()) = %v, want %v", got, v)
	}
}

func TestNormalizeZeroPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Vec3{}.Normalize() did not panic, want panic on zero vector")
		}
	}()

	_ = Vec3{}.Normalize()
}

// TestMethodsDoNotMutateReceiver guards the value-semantics decision in
// CLAUDE.md: every method takes a value receiver and returns a new Vec3, so no
// operation may ever modify the vector it was called on.
func TestMethodsDoNotMutateReceiver(t *testing.T) {
	original := Vec3{1, 2, 3}
	other := Vec3{4, 5, 6}

	v := original
	_ = v.Add(other)
	_ = v.Sub(other)
	_ = v.Neg()
	_ = v.Mult(other)
	_ = v.Cross(other)
	_ = v.Scale(2)
	_ = v.Normalize()
	_ = v.Dot(other)
	_ = v.Length()
	_ = v.LengthSquared()

	if v != original {
		t.Errorf("receiver mutated: got %v, want %v", v, original)
	}
}

// TestCrossBasisVectors pins the handedness of the coordinate system. In a
// right-handed system X×Y=+Z, and CLAUDE.md commits to right-handed. If these
// come out negated, the operand order in Cross is swapped and every camera
// basis built on it will be mirrored.
func TestCrossBasisVectors(t *testing.T) {
	var (
		unitX = Vec3{1, 0, 0}
		unitY = Vec3{0, 1, 0}
		unitZ = Vec3{0, 0, 1}
	)

	tests := []struct {
		name string
		v, o Vec3
		want Vec3
	}{
		{"X cross Y is +Z", unitX, unitY, unitZ},
		{"Y cross Z is +X", unitY, unitZ, unitX},
		{"Z cross X is +Y", unitZ, unitX, unitY},
		{"Y cross X is -Z", unitY, unitX, unitZ.Neg()},
		{"Z cross Y is -X", unitZ, unitY, unitX.Neg()},
		{"X cross Z is -Y", unitX, unitZ, unitY.Neg()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Cross(tt.o); !vecApproxEqual(got, tt.want) {
				t.Errorf("%v.Cross(%v) = %v, want %v", tt.v, tt.o, got, tt.want)
			}
		})
	}
}

func TestCross(t *testing.T) {
	tests := []struct {
		name string
		v, o Vec3
		want Vec3
	}{
		{"general case", Vec3{1, 2, 3}, Vec3{4, 5, 6}, Vec3{-3, 6, -3}},
		{"self is zero", Vec3{1, 2, 3}, Vec3{1, 2, 3}, Vec3{0, 0, 0}},
		{"parallel is zero", Vec3{1, 2, 3}, Vec3{2, 4, 6}, Vec3{0, 0, 0}},
		{"antiparallel is zero", Vec3{1, 2, 3}, Vec3{-1, -2, -3}, Vec3{0, 0, 0}},
		{"zero operand", Vec3{1, 2, 3}, Vec3{}, Vec3{0, 0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Cross(tt.o); !vecApproxEqual(got, tt.want) {
				t.Errorf("%v.Cross(%v) = %v, want %v", tt.v, tt.o, got, tt.want)
			}
		})
	}
}

// TestCrossIsAnticommutative catches a partial sign error: swapping the
// operands must negate the result, component for component.
func TestCrossIsAnticommutative(t *testing.T) {
	a, b := Vec3{1.5, -2.25, 3.75}, Vec3{-0.5, 4, 2}
	if got, want := a.Cross(b), b.Cross(a).Neg(); !vecApproxEqual(got, want) {
		t.Errorf("a.Cross(b) = %v, want -(b.Cross(a)) = %v", got, want)
	}
}

// TestCrossIsPerpendicular is the property the camera basis depends on: the
// result must be orthogonal to both inputs. A single swapped term in Cross
// still passes the basis-vector cases but fails here.
func TestCrossIsPerpendicular(t *testing.T) {
	pairs := []struct{ a, b Vec3 }{
		{Vec3{1, 2, 3}, Vec3{4, 5, 6}},
		{Vec3{1.5, -2.25, 3.75}, Vec3{-0.5, 4, 2}},
		{Vec3{-1, -1, 2}, Vec3{3, 0, -4}},
	}

	for _, p := range pairs {
		c := p.a.Cross(p.b)
		if got := c.Dot(p.a); !approxEqual(got, 0) {
			t.Errorf("(%v x %v).Dot(%v) = %v, want 0", p.a, p.b, p.a, got)
		}
		if got := c.Dot(p.b); !approxEqual(got, 0) {
			t.Errorf("(%v x %v).Dot(%v) = %v, want 0", p.a, p.b, p.b, got)
		}
	}
}

// TestCrossMagnitude verifies |a x b| = |a||b|sin(theta) for the perpendicular
// case, where sin(theta) is 1 and the magnitude is just the product of lengths.
func TestCrossMagnitude(t *testing.T) {
	a, b := Vec3{3, 0, 0}, Vec3{0, 4, 0}
	if got, want := a.Cross(b).Length(), 12.0; !approxEqual(got, want) {
		t.Errorf("|%v x %v| = %v, want %v", a, b, got, want)
	}
}

func TestCrossIsLinearInScale(t *testing.T) {
	a, b := Vec3{1.5, -2.25, 3.75}, Vec3{-0.5, 4, 2}
	if got, want := a.Scale(3).Cross(b), a.Cross(b).Scale(3); !vecApproxEqual(got, want) {
		t.Errorf("(3a) x b = %v, want 3(a x b) = %v", got, want)
	}
}
