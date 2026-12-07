// You can edit this code!
// Click here and start typing.
package main

import "fmt"

type Product struct {
	name    string
	price   int
	company string
}

func newPro(name string, price int, company string) Product {

	p := Product{
		name:    name,
		price:   price,
		company: company,
	}
	return p
}

func run(p *Product) {
	p.name = "xyz"
}

func main() {
	p := Product{
		name:    "iPhone 15 Pro",
		price:   1000,
		company: "Apple Inc.",
	}

	fmt.Println("Product Name:", p.name)

	run(&p)

	fmt.Println("Product Name after function call:", p.name)
}
