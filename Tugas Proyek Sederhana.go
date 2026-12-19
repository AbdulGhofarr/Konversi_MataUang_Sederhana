package main

import "fmt"

func main() {
	var nama, mataUang, lanjut string
	var jumlahTransaksi int
	var rupiah, hasil, totalRupiah float64
	var isTransaksiBesar, valid bool

	lanjut = "y"
	jumlahTransaksi = 0
	totalRupiah = 0

	fmt.Println("=== APLIKASI KONVERSI MATA UANG (IDR) ===")
	fmt.Print("Masukkan Nama Anda: ")
	fmt.Scan(&nama)

	for lanjut == "y" || lanjut == "Y" {
		// 1. Validasi Nominal Rupiah (tidak boleh <= 0)
		valid = false
		for !valid {
			fmt.Print("\nMasukkan nominal Rupiah (IDR): ")
			fmt.Scan(&rupiah)
			if rupiah > 0 {
				valid = true
			} else {
				fmt.Println("Error: Nominal Rupiah harus lebih dari 0!")
			}
		}

		// 2. Validasi Pilihan Mata Uang (mendukung huruf besar maupun kecil)
		valid = false
		for !valid {
			fmt.Print("Pilih mata uang tujuan (USD / JPY / EUR): ")
			fmt.Scan(&mataUang)
			if mataUang == "USD" || mataUang == "usd" ||
				mataUang == "JPY" || mataUang == "jpy" ||
				mataUang == "EUR" || mataUang == "eur" {
				valid = true
			} else {
				fmt.Println("Error: Pilihan tidak tersedia! Ketik USD, JPY, atau EUR.")
			}
		}

		// 3. Percabangan Perhitungan Kurs
		if mataUang == "USD" || mataUang == "usd" {
			hasil = rupiah / 18392
			mataUang = "USD"
		} else if mataUang == "JPY" || mataUang == "jpy" {
			hasil = rupiah / 115
			mataUang = "JPY"
		} else {
			hasil = rupiah / 20151
			mataUang = "EUR"
		}

		fmt.Printf("Hasil Konversi: Rp%.2f = %.2f %s\n", rupiah, hasil, mataUang)

		// 4. Penggunaan tipe data bool untuk cek transaksi besar
		if rupiah >= 10000000 {
			isTransaksiBesar = true
		} else {
			isTransaksiBesar = false
		}

		if isTransaksiBesar {
			fmt.Println("Catatan: Transaksi >= Rp10.000.000 (Wajib melampirkan identitas/KTP).")
		}

		// Update rekap
		jumlahTransaksi = jumlahTransaksi + 1
		totalRupiah = totalRupiah + rupiah

		fmt.Print("\nIngin konversi lagi? (y/n): ")
		fmt.Scan(&lanjut)
	}

	fmt.Println("\n=== REKAP TRANSAKSI ===")
	fmt.Println("Nama Pengguna      :", nama)
	fmt.Println("Jumlah Transaksi   :", jumlahTransaksi, "kali")
	fmt.Printf("Total IDR Ditukar  : Rp%.2f\n", totalRupiah)
}
