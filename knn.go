package main

type KNNAlgo int

const (
	Auto KNNAlgo = iota
	BallTree
	KDTree
	BruteForce
)

type KNNDistance func(Vector, Vector) float64

const (
	Minkowski KNNDistance = iota
	Euclidian
	Manhattan
	Cosine
	Hamming
)

func NewKNN() KNN {
	return KNN{

		KNeighbors: 5,
		Weights:    "uniform",
	}
}

type KNN struct {
	KNeighbors int
	Weights    string
	Algorithm  KNNAlgo
	Metric     KNNDistance
}

func (k *KNN) Fit(X *Vector[T], y *Vector[T])

// func main() {
// 	fmt.Println("KNN, Fella.")
// }
