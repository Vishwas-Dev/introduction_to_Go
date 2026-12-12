package main

// Complex represents a custom complex number (Real + Imag*i)
// without using Go's built-in complex64 or complex128 types.
type Complex struct {
	Real float64 // Stores the real part
	Imag float64 // Stores the imaginary part
}

// Add takes another Complex number, adds their respective
// real and imaginary parts, and returns a new Complex struct.
func (c Complex) Add(other Complex) Complex {
	return Complex{
		Real: c.Real + other.Real,
		Imag: c.Imag + other.Imag,
	}
}

func main() {
	// Initialize two Complex numbers using struct literals
	c1 := Complex{Real: 3, Imag: 4} // 3 + 4i
	c2 := Complex{Real: 1, Imag: 2} // 1 + 2i

	// Call the Add method on c1, passing c2 as the argument
	result := c1.Add(c2)

	// Print the resulting real and imaginary parts (4 + 6i)
	println(result.Real, "+", result.Imag, "i")
}
