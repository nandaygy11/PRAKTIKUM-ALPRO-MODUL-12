package main

import "fmt"

func main() {
	var status string
	var durasi int
	var jumlahBadai, totalDurasi int

	fmt.Scan(&status, &durasi)

	for status == "Storm" {
		jumlahBadai++
		totalDurasi += durasi

		fmt.Scan(&status, &durasi)
	}

	fmt.Println("Total Storm =", jumlahBadai)
	fmt.Println("Total Duration =", totalDurasi, "minutes")
}