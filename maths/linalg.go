package maths

import (
	"errors"
	"math"
)

// Real Numbers + Integers types
type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Only int types
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

type Vector[T Numeric] []T

type Matrix[T Numeric] [][]T

var ErrDiffLenVectors = errors.New("vectors are not the same length")

func (v *Vector[T]) Same(w Vector[T]) bool {
	if len(*v) != len(w) {
		return false
	}

	for i := range w {
		if (*v)[i] != w[i] {
			return false
		}
	}

	return true
}

func (v *Vector[T]) SameLength(w *Vector[T]) bool {
	return len(*v) == len(*w)
}

// Adds one vector to another
func Add[T Numeric](pV, pW *Vector[T]) (Vector[T], error) {
	if !pV.SameLength(pW) {
		return nil, ErrDiffLenVectors
	}

	v, w := *pV, *pW
	new := make(Vector[T], len(v))
	for i := range v {
		new[i] = v[i] + w[i]
	}

	return new, nil
}

// Subtracts one vector from another
func Subtract[T Numeric](pV, pW *Vector[T]) (Vector[T], error) {
	if !pV.SameLength(pW) {
		return nil, ErrDiffLenVectors
	}

	v, w := *pV, *pW
	new := make(Vector[T], len(v))
	for i := range v {
		new[i] = v[i] - w[i]
	}

	return new, nil
}

// Multiplies a vector by a floating-number scalar.
func ScalarMultiplyFloat[T Numeric](pV *Vector[T], scalar float64) Vector[T] {
	v := *pV
	result := make(Vector[T], len(v))
	for i := range v {
		result[i] = T(float64(v[i]) * scalar)
	}
	return result
}

// Multiplies a vector by an integer scalar.
func ScalarMultiplyInt[T Numeric](pV *Vector[T], scalar int64) Vector[T] {
	v := *pV
	result := make(Vector[T], len(v))
	for i := range v {
		result[i] = T(int64(v[i]) * scalar)
	}
	return result
}

func DotProduct[T Numeric](pV, pW *Vector[T]) (float64, error) {
	if !pV.SameLength(pW) {
		return 0, ErrDiffLenVectors
	}

	v, w := *pV, *pW
	var dotProd float64
	for i := range v {
		dotProd += float64(v[i] * w[i])
	}

	return dotProd, nil
}

func SquareSum[T Numeric](pV *Vector[T]) float64 {
	val, _ := DotProduct(pV, pV)
	return val
}

func Magnitude[T Numeric](pV *Vector[T]) float64 {
	return math.Sqrt(SquareSum(pV))
}

func SquaredEuclidianDistance[T Numeric](pV, pW *Vector[T]) (float64, error) {
	sub, err := Subtract(pV, pW)
	if err != nil {
		return 0, err
	}
	return SquareSum(&sub), nil
}

func EuclidianDistance[T Numeric](pV, pW *Vector[T]) (float64, error) {
	sqd, err := SquaredEuclidianDistance(pV, pW)
	if err != nil {
		return 0, err
	}
	return math.Sqrt(sqd), nil
}

func ManhattanDistance[T Numeric](pV, pW *Vector[T]) (float64, error) {
	if !pV.SameLength(pW) {
		return 0, ErrDiffLenVectors
	}

	v, w := *pV, *pW
	var dist float64
	for i := range v {
		dist += math.Abs(float64(v[i] - w[i]))
	}

	return dist, nil
}

func MinkowskiDistance[T Numeric](pV, pW *Vector[T], p float64) (float64, error) {
	if !pV.SameLength(pW) {
		return 0, ErrDiffLenVectors
	}
	if p < 1 {
		return 0, errors.New("p deve ser maior ou igual a 1")
	}

	v, w := *pV, *pW
	var sum float64
	for i := range v {
		sum += math.Pow(math.Abs(float64(v[i]-w[i])), p)
	}

	return math.Pow(sum, 1/p), nil
}

func HammingDistance[T Numeric](pV, pW *Vector[T]) (float64, error) {
	if !pV.SameLength(pW) {
		return 0, ErrDiffLenVectors
	}

	v, w := *pV, *pW
	var mismatch float64
	for i := range v {
		if int64(v[i]) != int64(w[i]) {
			mismatch++
		}
	}

	return mismatch, nil
}

func CosineDistance[T Numeric](pV, pW *Vector[T]) (float64, error) {
	if !pV.SameLength(pW) {
		return 0, ErrDiffLenVectors
	}

	dot, err := DotProduct(pV, pW)
	if err != nil {
		return 0, err
	}

	magV, magW := Magnitude(pV), Magnitude(pW)

	return dot / (magV * magW), nil
}

func IdentityMatrix(n int) Matrix[int] {
	var mat Matrix[int]

	var val int
	for i := 0; i < n; i++ {
		row := make([]int, n)
		for j := 0; j < n; j++ {
			val = 0
			if i == j {
				val = 1
			}
			row[j] = val
		}
		mat = append(mat, row)
	}

	return mat
}

// func main() {
// 	pinto := []float64{1, 2, 3}
// 	v := Vector[float64](pinto)
// 	w := Vector[float64]{4, 5, 6}
// 	short := Vector[float64]{1, 2}

// 	fmt.Println("Same:", (&v).Same(w))
// 	fmt.Println("SameLength:", (&v).SameLength(&w))
// 	added, addErr := Add(&v, &w)
// 	fmt.Println("Add:", added, addErr)
// 	subtracted, subtractErr := Subtract(&v, &w)
// 	fmt.Println("Subtract:", subtracted, subtractErr)
// 	fmt.Println("ScalarMultiplyFloat:", ScalarMultiplyFloat(&v, 0.5))
// 	fmt.Println("ScalarMultiplyInt:", ScalarMultiplyInt(&v, 2))

// 	dot, dotErr := DotProduct(&v, &w)
// 	fmt.Println("DotProduct:", dot, dotErr)
// 	fmt.Println("SquareSum:", SquareSum(&v))
// 	fmt.Println("Magnitude:", Magnitude(&v))
// 	squaredDistance, squaredDistanceErr := SquaredEuclidianDistance(&v, &w)
// 	fmt.Println("SquaredEuclidianDistance:", squaredDistance, squaredDistanceErr)
// 	euclidianDistance, euclidianDistanceErr := EuclidianDistance(&v, &w)
// 	fmt.Println("EuclidianDistance:", euclidianDistance, euclidianDistanceErr)
// 	manhattanDistance, manhattanDistanceErr := ManhattanDistance(&v, &w)
// 	fmt.Println("ManhattanDistance:", manhattanDistance, manhattanDistanceErr)
// 	minkowskiDistance, minkowskiDistanceErr := MinkowskiDistance(&v, &w, 5)
// 	fmt.Println("MinkowskiDistance:", minkowskiDistance, minkowskiDistanceErr)
// 	hammingDistance, hammingDistanceErr := HammingDistance(&v, &w)
// 	fmt.Println("HammingDistance:", hammingDistance, hammingDistanceErr)
// 	cosineDistance, cosineDistanceErr := CosineDistance(&v, &w)
// 	fmt.Println("CosineDistance:", cosineDistance, cosineDistanceErr)
// 	fmt.Println("IdentityMatrix:", IdentityMatrix(3))

// 	_, mismatchErr := Add(&v, &short)
// 	fmt.Println("Add with different lengths:", mismatchErr)
// }
