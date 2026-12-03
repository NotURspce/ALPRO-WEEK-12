package main
import "fmt"

func main() {
	var status string
	var durasi, jumlahBadai, totalDurasi int 

	fmt.Scan(&status, &durasi)

	for status == "Storm" {
		jumlahBadai++ 
		totalDurasi += durasi
		fmt.Scan(&status, &durasi)
	}
	fmt.Println("Total storm =", jumlahBadai)
	fmt.Println("Total durasi =", totalDurasi, "minutes")
}