package main

type Complex struct {
	Real float64
	Imag float64
}

func (c Complex) Add(other Complex) Complex {
	return Complex{
		Real: c.Real + other.Real,
		Imag: c.Imag + other.Imag,
	}
}

func main() {
	c1 := Complex{Real: 3, Imag: 4}
	c2 := Complex{Real: 1, Imag: 2}

	result := c1.Add(c2)

	println(result.Real, "+", result.Imag, "i")
}
