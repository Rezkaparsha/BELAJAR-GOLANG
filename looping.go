package main

import "fmt"

func main() {
	// fmt.Println("Looping For Biasa")
	// for i:=1; i<=9; i+= 2{      // i:=1 mulai dari mana ; i<=9; berhenti atau stop dmna/ kondisinya apa;  i+= 2 instruksi untuk nanti outputnya
	// 	fmt.Println("perulangan ke -",i)
	// }

	// fmt.Println("Looping For mirip while")

	// i:= 1 // variable mulai

	// for i<=5{//kondisinya
	// 	fmt.Println("Perulangan -", i)//outputnya
	// 	i++//increment atau descrementnya
	// }

	
	// fmt.Println("Looping BREAK")
	// for i:=1; i<=10; i++{
	// 	if i == 5 {
	// 		break
	// 	}
	// 	fmt.Println("perulangan ke -",i)
	// }

	// 	fmt.Println("Looping CONTINUE")
	// for i:=1; i<=10; i++{
	// 	if i == 3 { //skip atau loncat dari angka 2 ke 4
	// 		continue
	// 	}
	// 	fmt.Println("perulangan ke -",i)
	// }
	
	// fmt.Println("looping  array,slice dengan metode range")
	// Buah:= []string{"Apel", "Anggur", "Melon", "Jeruk"}

	// for _, value := range Buah{ // "_" untuk tidak memunculkan indexnya atau "0,1,2,3" dan jika ingin memunculkan indexnya "_" diganti dengan index
	// 	fmt.Println("nama buah :", value)
	// }

		fmt.Println("looping MAP")

		bioUser := map[string]string{
			"nama" : "Rezka",
			"usia" : "19",
			"jenis kelamin" : "laki-laki",
			"alamat" : "cidamar",
		}

		for key, value := range bioUser {
			fmt.Println (key,":", value)
		}

}