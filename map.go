package main

import "fmt"


func main() {

	fmt.Println("---MAP---")

	Cats := map[string]string{
		"cat1" :"udin",
		"cat2" :"budi",
		"cat3" :"dani",
		"cat4" :"siti",
		"cat5" :"edo",
	}

	//perbedaan dengan array dan slice adalah di map kita bisa langsung memanggikanya dengan contoh "cat2" jadi tidak perlu [5] seperti yang dilakukan di array dan slice

	CountCat := len(Cats)//menghitung total 
	Cats["cat2"] = "bayu" // mengubah isi
	delete(Cats, "cat4") // hapus
	Cat2 := Cats["cat2"] // untuk menampilkan salah satu atau hanya ingin menampilkan beberapa

	fmt.Println("jumlah kucing yang ada di toko itu ada",CountCat,"kucing")
	fmt.Println("list nama kucing yang ada di udin pet shop", Cats)
	fmt.Println("nama kucing ke 2 adalah", Cat2)
}