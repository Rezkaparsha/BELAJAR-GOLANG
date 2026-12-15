package main

import "fmt"

//fungsi dengan parameter
func multiple(num1, num2 int) string{
	kali:= num1 * num2
	output:= fmt.Sprintf("angka %d dikali %d hasilnya adalah %d" , num1 , num2, kali)
	//%v   : Mencetak nilai dalam format bawaan (default)
	//%s   : Mencetak nilai bertipe string
	//%d   : Mencetak nilai bilangan bulat (integer)
	//%f   : Mencetak nilai bilangan desimal (float)
	//%T   : Mencetak tipe data dari variable tersebut
	//%+v  : Mencetak detail lengkap struct beserta nam fieldnya
	return output
}

// func hallo() string{ ini fungsi tanpa parameter
// 	return "hallo world" cara ke 2
// 	//fmt.Println("hallo world") cara 1
// }

// cara ke 1 ini bisa digunakan di luaar fungsi karna bersifat global
// var nama string = "Rezka"
// var usia int = 19
// var isComplete bool = true

func main() {
	
	fmt.Println(multiple(10, 20))

	// // cara ke 2 menggunakan short deklarasi tetapi hayan bisa digunakan di dalam function ini saja
	// nama:= "Rezka"
	// usia:= 19
	// isComplete:= true
	// tinggiBadan:= 69.5 //contoh
	// emoji := '🙏'//akan jadi angka untuk memunculkan emoji tersebut menggunakan 
	// //var emoji rune = '🙏'
	// //hallo() cara 1
	// // fmt.Println(hallo()) cara ke 2



	// fmt.Println("nama saya     :", nama)
	// fmt.Println("dan usia saya :", usia, "tahun")
	// fmt.Println("IsComplete    :", isComplete)
	// fmt.Println("Tinggi Badan  :", tinggiBadan)
	// fmt.Println("emoji  :", emoji)// dan ini untuk pemanggilannya fmt.Println("emoji  :", string(emoji))
}