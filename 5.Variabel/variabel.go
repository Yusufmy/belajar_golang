package main

import "fmt"

func main() {
	var firstName string
	var lastName string
	var fullName string

	firstName = "Maulana"
	fmt.Println(firstName)

	lastName = "Yusuf"
	fmt.Println(lastName)

	fullName = "Maulana Yusuf"
	fmt.Println(fullName)

	var ege = 20
	fmt.Println(ege)

	country := "Indonesia"
	fmt.Println(country)

	///DEKLARASI MULTIPLE VARIABEL
	var (
		name   = "Maulana Yusuf"
		old    = 20
		weight = 77.5
	)
	fmt.Println("Nama Saya :", name)
	fmt.Println("Umur :", old)
	fmt.Println("Berat Badan :", weight)

}
