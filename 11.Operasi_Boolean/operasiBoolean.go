package main

import "fmt"

func main() {
	var (
		ujian = 75
		absen = 75
	)

	var lulusUjian bool = ujian >= 80
	var lulusAbsen bool = absen >= 80

	var lulus bool = lulusUjian && lulusAbsen
	println("Lulus Ujian:", lulusUjian)
	println("Lulus Absen:", lulusAbsen)
	println("Lulus:", lulus)

	fmt.Println(ujian >= 75 && absen >= 75)

	for i := 1; i <= 10; i++ {
		fmt.Println("Perulangan ke-", i)

		if i == 5 {
			fmt.Println("Break dijalankan")
			break
		}
	}

	fmt.Println(ujian >= 75 && absen >= 75)
	
}