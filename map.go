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

	CountCat := len(Cats)//menghitung total 
	Cats["cat2"] = "bayu" // mengubah isi
	delete(Cats, "cat4") // hapus

	fmt.Println("jumlah kucing yang ada di toko itu ada",CountCat,"kucing")
	fmt.Println("list nama kucing yang ada di udin pet shop", Cats)
}