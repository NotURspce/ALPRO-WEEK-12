package main
import "fmt"

func main() {
	var target, jumlahTabungan, jumlahHari, nabung int

	fmt.Scan(&target)

	for jumlahTabungan < target {
		fmt.Scan(&nabung)
		jumlahTabungan += nabung
		jumlahHari++
	}

	fmt.Println(jumlahTabungan)
	fmt.Println(jumlahHari)

}
