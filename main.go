package main

import "fmt"

func main() {
	var angka1 float64
	var angka2 float64
	var hasil float64
	var operator string
	var valid bool = true

	// input angka 1
	fmt.Print("Masukkan angka pertama: ")
	fmt.Scanln(&angka1)
	// pemilihan operator aritmatika
	fmt.Print("Masukkan operator (+ - * /): ")
	fmt.Scanln(&operator)
	// input angka 2
	fmt.Print("Masukkan angka kedua: ")
	fmt.Scanln(&angka2)

	switch operator {
	case "+":
		hasil = angka1 + angka2
	case "-":
		hasil = angka1 - angka2
	case "*":
		hasil = angka1 * angka2
	case "/":
		if angka2 == 0 {
			valid = false
			fmt.Println("Tidak bisa membagi dengan 0")
		} else {
			hasil = angka1 / angka2

		}

	default:
		valid = false
		fmt.Println("Operator tidak valid")
	}

	if valid {
		fmt.Printf("Hasil dari %.2f %s %.2f = %.2f\n", angka1, operator, angka2, hasil)
	}

}
