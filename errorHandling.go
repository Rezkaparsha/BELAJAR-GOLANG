package main

import (
	"fmt"
)

// Response adalah struct generic.
// T bisa diganti dengan tipe data apa pun (string, int, bool, dll).
type Response[T any] struct {
	Data    T
	message string
}

// Fungsi generic (contoh)
// Bisa menerima data dengan tipe apa pun.
// func PrintData[T any](data T) {
// 	fmt.Println(data)
// }

func main() {

	// Membuat object Response dengan tipe string
	user1 := Response[string]{
		Data:    "Rezka",
		message: "Successss",
	}

	// Membuat object Response dengan tipe int
	response2 := Response[int]{
		Data:    200,
		message: "100",
	}

	// Menampilkan isi struct
	fmt.Println(user1)
	fmt.Println(response2)

	// Contoh penggunaan fungsi generic
	// PrintData("Rezka")
	// PrintData(30)
	// PrintData(true)
}