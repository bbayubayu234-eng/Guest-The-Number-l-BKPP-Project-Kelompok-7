package main

import "fmt"

func main() {
	var angkaRahasia int = 60
	var tebakan int
	var jumlahTebakan int = 0
	var statusTebak bool = false

	fmt.Println("=== PERMAINAN TEBAK ANGKA RAHASIA ===")
	fmt.Println("Tebak sebuah angka antara 1 sampai 100! (Maksimal 3 percobaan)")

	// Loop berjalan selama belum ketebak DAN percobaan masih di bawah 3
	for statusTebak == false && jumlahTebakan < 3 {
		fmt.Printf("\nPercobaan ke-%d - Masukkan tebakan Anda: ", jumlahTebakan+1)
		fmt.Scan(&tebakan)
		jumlahTebakan = jumlahTebakan + 1

		if tebakan > angkaRahasia {
			fmt.Println("Terlalu besar! Coba angka yang lebih kecil.")
		} else if tebakan < angkaRahasia {
			fmt.Println("Terlalu kecil! Coba angka yang lebih besar.")
		} else {
			statusTebak = true
			fmt.Printf("SELAMAT! Tebakan Anda benar dalam %d kali percobaan.\n", jumlahTebakan)
		}
	}
	if statusTebak == false {
		fmt.Println("\nTebakan Anda gagal! Kesempatan 3 kali sudah habis, Angka rahasianya adalah:", angkaRahasia)
	}
}
