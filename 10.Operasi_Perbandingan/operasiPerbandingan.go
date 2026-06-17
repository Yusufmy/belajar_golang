package main

import "fmt"

func main() {
	var (
		name1 string = "Maulana"
		name2 string = "Maulana"

		value1 int = 10
		value2 int = 20
	)
	

	var result bool = name1 == name2
	fmt.Println("Hasil Result dari nama = ", result)

	result = value1 > value2
	fmt.Println("Hasil Result Value1 Lebih Besar Dari Value2 = ", result)

	result = value1 < value2
	fmt.Println("Hasil Result Value1 Lebih Kecil Dari Value2 = ", result)

	result = value1 >= value2
	fmt.Println("Hasil Result Value1 Lebih Besar Atau Sama Dengan Value2 = ", result)

	result = value1 <= value2
	fmt.Println("Hasil Result Value1 Lebih Kecil Atau Sama Dengan Value2 = ", result)
}