# Program Konversi Mata Uang Sederhana

Tugas Proyek Mata Kuliah Berpikir Komputasional dan Pengenalan Pemrograman  
Prodi S1 Teknologi Informasi 

## Deskripsi 
Program Konversi Mata Uang Sederhana berbasis teks (*Command Line Interface* / CLI). Menggunakan Bahasa Pemrograman Golang(GO). Program Ini Menghitung Konversi Nilai Tukar Mata Uang Rupiah (**IDR**) Ke Tiga Mata Uang (**USD**, **JPY**, **EUR**) Serta Merekap Total Transaksi Pengguna.

## Nama Anggota
- Muhammad Abdul Ghofar - 110022600096
- Fardhan Aufa - 

**Fitur & Penanganan Error:**
1. **Validasi Nominal:** Menolak input Rupiah `<= 0` dan menampilkan pesan *error*.
2. **Validasi Mata Uang:** Hanya menerima pilihan `USD`, `JPY`, atau `EUR` (huruf besar maupun kecil).
3. **Cek Transaksi Besar (boolean):** Menampilkan peringatan verifikasi KTP jika nominal `>= Rp10.000.000`.
4. **Perulangan & Rekap:** Mendukung transaksi berulang dan menampilkan total transaksi di akhir sesi.

---

## Atribut / Data (Kamus Variabel)

| Nama Variabel | Tipe Data | Keterangan / Fungsi dalam Program |
| :--- | :--- | :--- |
| `nama` | `string` | Menyimpan nama pengguna yang melakukan transaksi. |
| `mataUang` | `string` | Menyimpan pilihan kode mata uang tujuan (`USD`, `JPY`, atau `EUR`). |
| `lanjut` | `string` | Menyimpan konfirmasi pengguna untuk mengulang transaksi (`y` atau `n`). |
| `jumlahTransaksi` | `int` | Menghitung total banyaknya transaksi konversi yang berhasil dilakukan. |
| `rupiah` | `float64` | Menyimpan nominal uang Rupiah (IDR) yang diinputkan pengguna. |
| `hasil` | `float64` | Menyimpan hasil perhitungan konversi ke mata uang asing tujuan. |
| `totalRupiah` | `float64` | Menyimpan akumulasi total nominal Rupiah dari seluruh transaksi. |
| `isTransaksiBesar` | `bool` | Menandai status transaksi bernilai besar (`true` jika `rupiah >= 10000000`). |
| `valid` | `bool` | Menandai status keabsahan input pengguna pada perulangan validasi *error*. |

---

## Flowchart

*(Catatan: Upload file gambar flowchart ke repositori dengan nama `flowchart.png` agar gambar otomatis muncul di bawah ini)*

![Flowchart Konversi Mata Uang](flowchart.png)

### Penjelasan Alur Program:
1. **Mulai & Inisialisasi:** Program dimulai dengan mengatur nilai awal variabel `lanjut = "y"`, `totalRupiah = 0`, dan `jumlahTransaksi = 0`, lalu meminta pengguna memasukkan `nama`.
2. **Perulangan Utama (`lanjut == "y"`):** Program mengecek apakah pengguna ingin melakukan transaksi. Jika ya, program masuk ke tahap input data; jika tidak, program langsung mencetak rekap akhir dan selesai.
3. **Validasi Input Nominal & Mata Uang:**
   * Pengguna memasukkan nominal `rupiah`. Jika nilainya `<= 0`, program menampilkan pesan *error* dan mengulang permintaan input hingga angka valid.
   * Pengguna memilih `mataUang` (`USD`, `JPY`, atau `EUR`). Jika pilihan tidak sesuai, program menampilkan pesan *error* dan meminta input ulang.
4. **Percabangan Perhitungan Kurs:** Program membagi nominal `rupiah` dengan nilai kurs sesuai mata uang yang dipilih (`16000` untuk USD, `105` untuk JPY, atau `17500` untuk EUR), lalu mencetak hasil konversinya.
5. **Pengecekan Transaksi Besar & Rekap:** Program mengecek apakah nominal `rupiah >= 10000000`. Jika benar (`true`), program menampilkan catatan wajib verifikasi KTP. Selanjutnya, program menambahkan jumlah transaksi dan total rupiah ke variabel rekap, lalu menanyakan apakah pengguna ingin mengonversi lagi (`lanjut`).

---

## Pseudocode Program

```text
Program KonversiMataUang
kamus
    nama, mataUang, lanjut : string
    jumlahTransaksi : integer
    rupiah, hasil, totalRupiah : real
    isTransaksiBesar, valid : boolean

algoritma
    lanjut <- "y"
    jumlahTransaksi <- 0
    totalRupiah <- 0

    output("Masukkan Nama Anda: ")
    input(nama)

    while lanjut == "y" or lanjut == "Y" do
        valid <- false
        while not valid do
            output("Masukkan nominal Rupiah (IDR): ")
            input(rupiah)
            if rupiah > 0 then
                valid <- true
            else
                output("Error: Nominal Rupiah harus lebih dari 0.")
            endif
        endwhile

        valid <- false
        while not valid do
            output("Pilih mata uang tujuan (USD / JPY / EUR): ")
            input(mataUang)
            if mataUang == "USD" or mataUang == "JPY" or mataUang == "EUR" then
                valid <- true
            else
                output("Error: Pilihan hanya USD, JPY, atau EUR.")
            endif
        endwhile

        if mataUang == "USD" then
            hasil <- rupiah / 16000
        else if mataUang == "JPY" then
            hasil <- rupiah / 105
        else
            hasil <- rupiah / 17500
        endif

        output("Hasil Konversi: ", hasil, " ", mataUang)

        if rupiah >= 10000000 then
            isTransaksiBesar <- true
        else
            isTransaksiBesar <- false
        endif

        if isTransaksiBesar then
            output("Info: Transaksi >= Rp10.000.000 (Wajib verifikasi identitas).")
        endif

        jumlahTransaksi <- jumlahTransaksi + 1
        totalRupiah <- totalRupiah + rupiah

        output("Konversi lagi? (y/n): ")
        input(lanjut)
    endwhile

    output("Terima kasih, ", nama)
    output("Total Transaksi: ", jumlahTransaksi)
    output("Total Rupiah Dikonversi: ", totalRupiah)
endprogram
```

---

## Cara Menjalankan Program
1. Pastikan **Go** sudah terinstal di komputer.
2. Buka terminal di folder repositori ini.
3. Jalankan perintah berikut:
   ```bash
   go run konversi_uang.go
   ```

