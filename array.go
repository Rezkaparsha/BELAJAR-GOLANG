package main

import "fmt"

func main() {
	fmt.Println("---Array---")

	nilai := [5] uint{50, 66, 77, 88, 99}
	panjangNilai := len(nilai)
	nilai4 := nilai[4]
	fmt.Println(nilai)
	fmt.Println("panjang nilainya adalah :", panjangNilai)
	fmt.Println("Nilai 4:", nilai4)

	//array di dalam array
	kumpulanNilai := [2][5] int {{50, 66, 77, 88, 99},{150, 155, 160, 165, 170}}
	kumpulanNilai1 := kumpulanNilai[0][4]


	kumpulanNilai[0] = [5]int{2, 5, 6, 7, 8}

	fmt.Println(kumpulanNilai)
	fmt.Println(kumpulanNilai1)
}