package main

import "fmt"

func main() {


	//balita : 1-5 tahun
	//anak-anak : 6-10 tahun
	//remaja : 11-19 tahun
	//dewasa : 20-60 tahun
	//lansia : 60 ke atas


	var nama string
	var usia int

	fmt.Print("Masukan Nama :")
	fmt.Scanln(&nama)
	fmt.Print("masukan usia :")
	fmt.Scanln(&usia)

	fmt.Println(nama)
	fmt.Println(usia)

	if nama == ""{
		fmt.Println("nama belum di isi")
	} else if nama != ""{
		if usia > 0 && usia <= 5 {
		fmt.Println("hallo", nama,"anda termasuk ke usia belita")
	} else if usia > 5 && usia <=11{
		fmt.Println("hallo", nama, "anda termasuk ke usia anak-anak")
	} else if usia >11 && usia <=19 {
		fmt.Println("Halo" , nama, "anda termasuk ke usia remaja")
	} else if usia >19 && usia <=60 {
		fmt.Println("hallo", nama, "anda termasuk ke usia dewasa")
	} else if usia >60 {
		fmt.Println("hallo", nama, "anda termasuk ke usia lansia")
	} else {
		fmt.Println("halo", nama, "untuk usia hanya bisa berupa angka")
	}
  }
}