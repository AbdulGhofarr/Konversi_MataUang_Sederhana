# Program Konversi Mata Uang Sederhana

Tugas Proyek Mata Kuliah Berpikir Komputasional dan Pengenalan Pemrograman  
Prodi S1 Teknologi Informasi 

## Deskripsi 
Program Konversi Mata Uang Sederhana berbasis teks (*Command Line Interface* / CLI). Menggunakan Bahasa Pemrograman Golang(GO). Program Ini Menghitung Konversi Nilai Tukar Mata Uang Rupiah (**IDR**) Ke Tiga Mata Uang (**USD**, **JPY**, **EUR**) Serta Merekap Total Transaksi Pengguna.

## Nama Anggota
- Muhammad Abdul Ghofar - 110022600096
- Fardhan Aufa Dzahab - 110022600123

## Fitur & Penanganan Error:
1. **Validasi Nominal:** Menolak input Rupiah `<= 0` dan menampilkan pesan *error*.
2. **Validasi Mata Uang:** Hanya menerima pilihan `USD`, `JPY`, atau `EUR` (huruf besar maupun kecil).
3. **Cek Transaksi Besar (boolean):** Menampilkan peringatan verifikasi KTP jika nominal `>= Rp10.000.000`.
4. **Perulangan & Rekap:** Mendukung transaksi berulang dan menampilkan total transaksi di akhir sesi.

---

## Kamus Data
| Nama Variabel | Tipe Data | Keterangan / Fungsi dalam Program |
| :--- | :--- | :--- |
| `nama` | `string` | Menyimpan nama pengguna yang melakukan transaksi. |
| `mataUang` | `string` | Menyimpan pilihan kode mata uang tujuan (`USD`, `JPY`, atau `EUR`). |
| `lanjut` | `string` | Menyimpan konfirmasi pengguna untuk mengulang transaksi (`y` atau `n`). |
| `jumlahTransaksi` | `int` | Menghitung total banyaknya transaksi konversi yang berhasil dilakukan. |
| `rupiah` | `float64` | Menyimpan nominal uang Rupiah (IDR) yang diinputkan pengguna. |
| `hasil` | `float64` | Menyimpan hasil perhitungan konversi ke mata uang asing tujuan. |
| `totalRupiah` | `float64` | Menyimpan akumulasi total nominal Rupiah dari seluruh transaksi. |
| `isBesar` | `bool` | Menandai status transaksi bernilai besar (`true` jika `rupiah >= 10000000`). |

---

## Flowchart
![Flowchart Konversi Mata Uang](flowchart.png.png)
---

### Penjelasan Alur Flowchart

1. **Input & Validasi:** Pengguna memasukkan nama, nominal Rupiah (`> 0`), dan kode mata uang (`USD`/`JPY`/`EUR`); jika tidak sesuai, muncul pesan *error*.
2. **Hitung & Cek Batas:** Nominal valid dibagi sesuai kurs (`18392`, `115`, atau `20151`)
     dan dicek jika mencapai `>= Rp10.000.000` Wajib Melampirkan KTP
4. **Perulangan & Rekap:** Transaksi diulang jika pengguna memilih `y`, lalu total transaksi dicetak saat program selesai.

## Pseudocode Program
```text
Program KonversiMataUang
kamus
    nama, mataUang, lanjut : string
    jumlahTransaksi : integer
    rupiah, hasil, totalRupiah : real
    isBesar : boolean

algoritma
    lanjut <- "y"
    jumlahTransaksi <- 0
    totalRupiah <- 0

    output("Nama Anda: ")
    input(nama)

    while lanjut == "y" or lanjut == "Y" do
        output("Nominal Rupiah: ")
        input(rupiah)
        output("Tujuan (USD / JPY / EUR): ")
        input(mataUang)

        if rupiah <= 0 then
            output("Error: Nominal harus lebih dari 0!")
        else if mataUang == "USD" or mataUang == "usd" then
            hasil <- rupiah / 18392
            output("Hasil: ", hasil, " USD")
        else if mataUang == "JPY" or mataUang == "jpy" then
            hasil <- rupiah / 115
            output("Hasil: ", hasil, " JPY")
        else if mataUang == "EUR" or mataUang == "eur" then
            hasil <- rupiah / 20151
            output("Hasil: ", hasil, " EUR")
        else
            output("Error: Mata uang tidak valid!")
        endif

        if rupiah > 0 and (mataUang == "USD" or mataUang == "usd" or mataUang == "JPY" or mataUang == "jpy" or mataUang == "EUR" or mataUang == "eur") then
            jumlahTransaksi <- jumlahTransaksi + 1
            totalRupiah <- totalRupiah + rupiah

            isBesar <- rupiah >= 10000000
            if isBesar then
                output("Info: Transaksi besar (>= 10 juta), wajib KTP.")
            endif
        endif

        output("Lagi? (y/n): ")
        input(lanjut)
    endwhile

    output("Rekap ", nama, ": ", jumlahTransaksi, " transaksi | Total: Rp", totalRupiah)
endprogram

```

---
## Cara Menjalankan Program

**1. Clone Repository**

```bash
git https://github.com/AbdulGhofarr/Konversi_MataUang_Sederhana.git
```

**2. Masuk ke Folder Project**

```bash
cd Konversi_MataUang_Sederhana
```

**3. Jalankan Program**

```bash
go run Tugas Proyek Sederhana.go
```


