package main

import "fmt"

type Hero struct{
	Health uint
}

func AttackbyAnton(p *Hero) {
	p.Health -= 10
}

func main(){
	fmt.Println("--Pointer--")

	rusdi:= Hero{Health: 100}
	AttackbyAnton(&rusdi)
	fmt.Println(rusdi.Health) // 90

	// x:=10

	// var p *int = &x

	// fmt.Println("Nilai dari x :", x)
	// fmt.Println("Alamat x :", &x)
	// fmt.Println("Nilai Pointer :", p)
	// fmt.Println("Nilai yang ditunjukan:", *p)
}