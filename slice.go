package main

import "fmt"

func main() {

	fmt.Println("---Slice---")

	Buah := []string{"Pisang", "Apel", "Jeruk", "Nanas", "Anggur" }
	Buah1 := Buah[:3]
	Buah2 := Buah[2:]
	Buah[0] ="Banana" // ini untuk merubah contoh yang asalnya isinya pisang diubah jadi banana
	AddBuah := append(Buah, "salak", "melon", "nangka")// append itu untuk menambahkan isi atau nilai karna slice itu lebih fleksibel dibanding array

	fmt.Println(Buah)
	fmt.Println("jumlah buah di toko ini ada :" , len(Buah))
	fmt.Println("buah ke 3 :", Buah [2])
	fmt.Println("List buah 1 :", Buah1)
	fmt.Println("List buah 2 :", Buah2)
	fmt.Println("jenis buah telah ditambahkan menjadi",len(AddBuah),"buah")
	fmt.Println("jadi buah yang tersedia adalah", AddBuah)

}