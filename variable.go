package main

import "fmt"

func main() {

	// var name string(sebenarnya tidak usah pakai string karna golang sudah tahu isinya apa)
	// dan var bisa diganti dengan := dan := hanya digunakan diawal saja
	// name := "Rezka Parsha"
	// fmt.Println(name)

	// name = "Rezka Parsha Aqeela"
	// fmt.Println(name)

	//multiple variable
	var (
		firstName  = "Rezka"
		middleName = "Parsha"
		lastName   = "Aqeela"
	)
	fmt.Println(firstName)
	fmt.Println(middleName)
	fmt.Println(lastName)
}
