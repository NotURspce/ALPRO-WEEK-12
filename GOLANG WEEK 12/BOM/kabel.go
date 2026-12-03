package main
import "fmt"

func main() {
	var n, serial, potong int
	var kabel [6] string
	var merah, biru, kuning, putih, hitam int 
	var merahTerakhir, biruTerakhir int  

	fmt.Print("Jumlah kabel (3-6) : ")
	fmt.Scan(&n)
	if n < 3 || n > 6 {
		fmt.Println("Jumlah kabel harus 3 - 6")
		return
	}

	fmt.Println("warna tiap kabel di atas (merah/biru/kuning/putih/hitam)")
	for i := 0; i < n; i++ {
		fmt.Scan(&kabel[i])
		switch kabel[i] {
		case "merah":
			merah++
			merahTerakhir = i + 1
		case "biru":
			biru++
			biruTerakhir = i + 1
		case "kuning":
			kuning++
		case "putih":
			putih++
		case "hitam":
			hitam++
		default:
			fmt.Println("Warna tidak valid")
			return
		}
	}

	fmt.Print("Digit terakhir nomor seri: ")
	fmt.Scan(&serial)

	ganjil := serial%2 == 1
	terakhir := kabel[n-1]

	switch n {
	case 3:
		if merah == 0 {
			potong = 2
		} else if terakhir == "putih" {
			potong = 3 
		} else if biru > 1 {
			 potong = biruTerakhir
		} else {
			potong = 3
		}

	case 4:
		if merah > 1 && ganjil {
			potong = merahTerakhir
		} else if terakhir == "kuning" && merah == 0 {
			potong = 1
		} else if biru == 1 {
			potong = 1
		} else if kuning > 1 {
			potong = 4
		} else {
			potong = 2
		}
	
	case 5: 
		if terakhir == "hitam" && ganjil {
			potong = 4
		} else if merah == 1 && kuning > 1 {
			potong = 1
		} else if hitam == 0 {
			potong = 2
		} else {
			potong = 1
		}
	
	case 6:
		if kuning == 0 && ganjil {
			potong = 3
		} else if kuning == 1 && putih > 1 {
			potong = 4
		} else if merah == 0 {
			potong = 6
		} else {
			potong = 4
		}
	}
	fmt.Println("Potong kabel ke-", potong)
}