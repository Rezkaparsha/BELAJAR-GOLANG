package main

import "fmt"

func main() {

	var color string

	fmt.Print("masukan warna lampu lalu lintas :")
	fmt.Scanln(&color)

	switch color {
	case "red":
		fmt.Println("Berhenti")
	case "yellow":
		fmt.Println("hati-hati")
	case "green":
		fmt.Println("jalan")
	default:
		fmt.Println("warna tidak ditemukan")
	}
	// switch case digunakan untuk kondisi yang simpel atau sederhana
}
