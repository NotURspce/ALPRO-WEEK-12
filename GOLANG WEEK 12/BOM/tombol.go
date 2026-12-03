package main
import "fmt"

func main() {
	var warna, teks, strip, label string
	var baterai int
	var menyala bool
	var tekanLepas bool

	fmt.Print("Warna tombol (biru/putih/kuning/merah/lain): ")
	fmt.Scan(&warna)
	fmt.Print("Tulisan pada tombol (Abort/Detonate/Hold/lain): ")
	fmt.Scan(&teks)
	fmt.Print("Jumlah baterai: ")
	fmt.Scan(&baterai)
	fmt.Print("Ada indikator menyala? (true/false): ")
	fmt.Scan(&menyala)
	if menyala {
		fmt.Print("Label indikator menyala (CAR/FRK/lain): ")
		fmt.Scan(&label)
	}

	// Menentukan tindakan sesuai aturan, dicek berurutan
	if warna == "biru" && teks == "Abort" {
		tekanLepas = false
	} else if baterai > 1 && teks == "Detonate" {
		tekanLepas = true
	} else if warna == "putih" && menyala && label == "CAR" {
		tekanLepas = false
	} else if baterai > 2 && menyala && label == "FRK" {
		tekanLepas = true
	} else if warna == "kuning" {
		tekanLepas = false
	} else if warna == "merah" && teks == "Hold" {
		tekanLepas = true
	} else {
		tekanLepas = false
	}

	if tekanLepas {
		fmt.Println("Tekan dan langsung lepaskan tombolnya")
		return
	}

	fmt.Println("Tekan dan tahan tombol")
	fmt.Print("Warna strip (biru/putih/kuning/lain): ")
	fmt.Scan(&strip)

	switch strip {
	case "biru":
		fmt.Println("Lepaskan ketika hitung mundur ada angka 4 di posisi mana pun")
	case "putih":
		fmt.Println("Lepaskan ketika hitung mundur ada angka 1 di posisi mana pun")
	case "kuning":
		fmt.Println("Lepaskan ketika hitung mundur ada angka 5 di posisi mana pun")
	default:
		fmt.Println("Lepaskan ketika hitung mundur ada angka 1 di posisi mana pun")
	}
}