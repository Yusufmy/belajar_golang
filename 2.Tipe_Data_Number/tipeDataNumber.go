///TIPE DATA INTEGER (1)
///TIPE DATA     ////NILAI MINIMUM     ///NILAI MAKSIMUM
///int8          ///-128               ///127
///int16         ///-32768             ///32768
///int32         ///-2147483648        ///2147483647
///int64         ///-9223372036854775808  ///9223372036854775807

///TIPE DATA INTEGER (2)
///TIPE DATA     ////NILAI MINIMUM     ///NILAI MAKSIMUM
///uint8         ///0                  ///255
///uint16        ///0                  ///65535
///uint32        ///0                  ///4294967295
///uint64        ///0                  ///18446744073709551615

///TIPE DATA INTEGER (2)
///TIPE DATA     ////NILAI MINIMUM     ///NILAI MAKSIMUM
///float32       ///1.18x10^-38        ///3.4x10^38
///float64       ///2.23x10^-308       ///1.8x10^308
///complex64     ///complex numbers with float32 real and imaginary parts.
///complex128    ///complex numbers with float64 real and imaginary parts.

///ALIAS
///TIPE DATA     ///ALIAS UNTUK
///byte          ///uint8
///rune          ///int32
///int           ///Minimal int32
///uint          ///Minimal uint32

// /KODE PROGGRAM
package main

import "fmt"

func main(){
	fmt.Println("Satu", 1)
	fmt.Println("Dua", 2)
	fmt.Println("Tiga Koma Lima", 3.5)
}