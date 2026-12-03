package main
import "fmt"

func main() {
	var hargaMakanan, jumlah int

	fmt.Scan(&hargaMakanan)
	for hargaMakanan != 0 {
		jumlah += hargaMakanan
		fmt.Scan(&hargaMakanan)
	}

	if jumlah >= 100000 {
		jumlah = jumlah * 90 / 100
	}

	fmt.Print(jumlah)
}
