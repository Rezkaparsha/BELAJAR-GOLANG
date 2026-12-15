package main

import "fmt"

// INTERFACE
// Interface adalah kumpulan method (kontrak).
// Siapa pun struct yang memiliki method getPerimeter()
// otomatis dianggap sebagai Shape.
type Shape interface {
	getPerimeter() uint
}

// STRUCT SQUARE
// Square merepresentasikan persegi.
type Square struct {
	width uint
}

// STRUCT TRIANGLE
// Triangle merepresentasikan segitiga.
type Triangle struct {
	a uint
	b uint
	c uint
}

// IMPLEMENTASI METHOD PADA TRIANGLE
// Method getPerimeter milik Triangle.
// Karena Triangle memiliki method ini,
// maka Triangle otomatis memenuhi interface Shape.
func (t Triangle) getPerimeter() uint {
	return t.a + t.b + t.c
	// keliling segitiga = a + b + c
}

// IMPLEMENTASI METHOD PADA SQUARE
// Method getPerimeter milik Square.
// Karena Square memiliki method ini,
// maka Square juga memenuhi interface Shape.
func (s Square) getPerimeter() uint {
	return 4 * s.width
	// keliling persegi = 4 x sisi
}

// MAIN PROGRAM
func main() {

	// Variabel shape1 bertipe Shape (interface)
	// namun diisi oleh object Triangle
	var shape1 Shape = Triangle{
		a: 2,
		b: 2,
		c: 2,
	}

	fmt.Println(shape1)

	// Memanggil method getPerimeter milik Triangle
	fmt.Println(shape1.getPerimeter())

	// Variabel shape2 bertipe Shape
	// namun diisi object Square
	var shape2 Shape = Square{
		width: 10,
	}

	// Memanggil method getPerimeter milik Square
	fmt.Println(shape2.getPerimeter())
}
