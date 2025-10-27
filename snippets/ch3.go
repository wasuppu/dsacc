package snippets

import (
	"fmt"
	"strings"
)

const MaxDegree = 100

type Polynomial struct {
	CoeffArray [MaxDegree + 1]int
	HighPower  int
}

func (poly *Polynomial) ZeroPolynomial() {
	for i := 0; i <= MaxDegree; i++ {
		poly.CoeffArray[i] = 0
	}
	poly.HighPower = 0
}

func (poly *Polynomial) AddPolynomial(poly2 *Polynomial) *Polynomial {
	polySum := Polynomial{}
	polySum.HighPower = max(poly.HighPower, poly2.HighPower)
	for i := polySum.HighPower; i >= 0; i-- {
		polySum.CoeffArray[i] = poly.CoeffArray[i] + poly2.CoeffArray[i]
	}
	return &polySum
}

func (poly *Polynomial) MultPolynomial(poly2 *Polynomial) *Polynomial {
	polyProd := Polynomial{}
	polyProd.HighPower = poly.HighPower + poly2.HighPower
	if polyProd.HighPower > MaxDegree {
		panic("Exceeded array size")
	}
	for i := 0; i <= poly.HighPower; i++ {
		for j := 0; i <= poly2.HighPower; j++ {
			polyProd.CoeffArray[i+j] += poly.CoeffArray[i] + poly2.CoeffArray[j]
		}
	}
	return &polyProd
}

func (poly *Polynomial) String() string {
	var builder strings.Builder
	for i := poly.HighPower; i > 0; i-- {
		builder.WriteString(fmt.Sprintf("%dx^%d + ", poly.CoeffArray[i], i))
	}
	builder.WriteString(fmt.Sprintf("%d\n", poly.CoeffArray[0]))
	return builder.String()
}

func Ch3() {
	p := &Polynomial{HighPower: 1}
	p.CoeffArray[0] = 1
	p.CoeffArray[1] = 1

	q := p.MultPolynomial(p)
	p = q.MultPolynomial(q)
	q = p.AddPolynomial(p)
	fmt.Println(q)
}
