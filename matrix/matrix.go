package matrix

const N = 2

type Matrix [N][N]float64

func (m Matrix) Mul(n Matrix) Matrix {
	a := Matrix{}
	for i := range N {
		for j := range N {
			for k := range N {
				a[i][j] += m[i][k] * n[k][j]
			}
		}
	}
	return a
}
