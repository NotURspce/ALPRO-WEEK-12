package main
import "fmt"

func main() {
	var berat, total, jumlah int

	for jumlah < 3 && total < 50 {
		fmt.Scan(&berat)
		total += berat
		jumlah++
	}
	if total >= 50 {
		fmt.Println(jumlah, total, "Target tercapai")
	} else {
		fmt.Println(jumlah, total, "Target belum tercapai")
	}
}