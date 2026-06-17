package main

import "fmt"

func main() {
	var (
		nilai32 int32  = 1000
		nilai64 int64  = int64(nilai32)
		nilai8  int8   = int8(nilai32)
		eString string = "Maulana Yusuf"
	)

	fmt.Println("Nilai 32 = ", nilai32)
	fmt.Println("Nilai 64 = ", nilai64)
	fmt.Println("Nilai 16 = ", nilai8)

	var e byte = eString[3]
	var eRuner string = string(e)

	fmt.Println("Nilai e = ", e)
	fmt.Println("Nilai e = ", eRuner)

}
