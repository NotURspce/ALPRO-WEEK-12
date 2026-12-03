package main
import "fmt"

func main() {
	var jam, jumlah, total, biaya int

	fmt.Scan(&jam)
	for jam != 0 {
		biaya = jam * 2000
		if jam >= 5 {
			biaya = biaya - 2000
		}
		total = total + biaya 
		jumlah = jumlah + 1
		fmt.Scan(&jam)
	}
	fmt.Println(jumlah, total)
}