///OPERATOR MATEMATIKA

///OPERATOR            ///KETERANGAN
///+                   ///PENJUMLAHAN
///-                   ///PENGURANGAN
///*                   ///PERKALIAN
///(/)                   ///PEMBAGIAN
///%                   ///MODULUS

///AUGMENTED ASSIGNMENT OPERATOR
///OPERATOR            ///AUGMENTED ASSIGNMENT
///a = a + 10          ///a += 10
///a = a - 10          ///a -= 10
///a = a * 10          ///a *= 10
///a = a / 10          ///a /= 10
///a = a % 10          ///a %= 10

///UNARY OPERATOR
///OPERATOR            ///KETERANGAN
///++                  ///INCREMENT (MENAMBAH 1)
///--                  ///DECREMENT (MENGURANGI 1)
///-                   ///NEGATIF
///+                   ///POSITIF
///!                   ///BOOLEAN KEBALIKAN (NOT)

package main

func main() {
	var (
		a int = 10
		b int = 5
	)

	//PENJUMLAHAN
	hasilPenjumlahan := a + b
	hasilPengurangan := a - b
	hasilPerkalian := a * b
	hasilPembagian := a / b
	hasilModulus := a % b
	println("Hasil Penjumlahan:", hasilPenjumlahan)
	println("Hasil Pengurangan:", hasilPengurangan)
	println("Hasil Perkalian:", hasilPerkalian)
	println("Hasil Pembagian:", hasilPembagian)
	println("Hasil Modulus:", hasilModulus)

	///AUGMENTED ASSIGNMENT OPERATOR
	a += 10
	println("Hasil a += 10:", a)
	a -= 10
	println("Hasil a -= 10:", a)
	a *= 10
	println("Hasil a *= 10:", a)
	a /= 10
	println("Hasil a /= 10:", a)
	a %= 10
	println("Hasil a %= 10:", a)

	///UNARY OPERATOR
	var i = 10
	i++
	println("Hasil i++:", i)

	var negatif = -100
	var positif = +100

	println("Hasil negatif:", negatif)
	println("Hasil positif:", positif)

}
