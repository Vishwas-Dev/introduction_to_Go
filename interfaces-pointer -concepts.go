
package main

import "fmt"

// CONCEPT 1: STRUCT
type Product struct {
	name    string
	price   int
	company string
}

// CONCEPT 1: CONSTRUCTOR-LIKE FUNCTION
func newPro(name string, price int, company string) Product {
	p := Product{
		name:    name,
		price:   price,
		company: company,
	}
	return p
}

// CONCEPT 1: POINTER RECEIVER THROUGH FUNCTION PARAMETER
func run(p *Product) {
	p.name = "xyz"
}

// CONCEPT 2: INTERFACE
// Any type implementing these two methods
// satisfies the SellableProduct interface.
type SellableProduct interface {
	buy()
	getDiscount() int
}

// CONCEPT 2: METHODS IMPLEMENTING THE INTERFACE
func (p *Product) buy() {
	fmt.Println("Buying product:", p.name)
}

func (p *Product) getDiscount() int {
	discount := p.price * 20 / 100
	return discount
}

// CONCEPT 2: FUNCTION ACCEPTING AN INTERFACE
// It can accept any type satisfying SellableProduct.
func check_discount_and_buy(p SellableProduct) {
	discount := p.getDiscount()

	if discount > 30 {
		fmt.Println("Discount is good, buying the product.")
		p.buy()
	} else {
		fmt.Println("Discount is not good, not buying.")
	}
}

func main() {
	p := Product{
		name:    "iPhone 15 Pro",
		price:   1000,
		company: "Apple Inc.",
	}

	fmt.Println("Product Name:", p.name)

	// CONCEPT 1: Pass the address of p.
	// run() modifies the original Product.
	run(&p)

	fmt.Println("Product Name after function call:", p.name)

	// CONCEPT 2: Pass *Product as SellableProduct.
	// *Product satisfies the interface because it has both methods.
	check_discount_and_buy(&p)
}
