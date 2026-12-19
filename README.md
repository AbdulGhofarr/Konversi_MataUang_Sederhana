# Keuangan Mahasiswa (CLI)

Aplikasi pencatat keuangan harian sederhana berbasis konsol (*Command Line Interface*) yang dibuat menggunakan bahasa pemrograman **Go (Golang)**. Program ini membantu mahasiswa mencatat pemasukan, pengeluaran, serta memantau sisa saldo secara langsung.

## ✨ Fitur Utama
* **Tambah Pemasukan:** Mencatat uang masuk dan menambahkannya ke total saldo (dilengkapi validasi agar nominal harus lebih dari 0).
* **Tambah Pengeluaran:** Mencatat uang keluar dan mengurangi saldo (dilengkapi pengecekan agar pengeluaran tidak melebihi saldo yang tersedia).
* **Lihat Saldo:** Menampilkan total sisa saldo terkini dalam format Rupiah (`Rp`).
* **Menu Interaktif:** Navigasi berbasis angka (`1–4`) yang berjalan berulang kali hingga pengguna memilih keluar.

## 🛠️ Teknologi yang Digunakan
* [Go (Golang)](https://go.dev) — Menggunakan *standard library* `fmt`.

## 🚀 Cara Menjalankan Program

1. **Clone repositori ini** ke komputer lokal kamu:
   ```bash
   git clone https://github.com
   ```

2. **Masuk ke direktori proyek:**
   ```bash
   cd Konversi_MataUang_Sederhana
   ```

3. **Jalankan file program Go:**
   ```bash
   go run "Tugas Proyek Sederhana.go"
   ```
   *(Catatan: Pastikan Go sudah terinstal di perangkatmu).*

## 💻 Contoh Tampilan Program
```text
================================
     KEUANGAN MAHASISWA
================================
1. Tambah Pemasukan
2. Tambah Pengeluaran
3. Lihat Saldo
4. Keluar
--------------------------------
Pilih menu: 1
Masukkan pemasukan: Rp 50000
Pemasukan berhasil ditambahkan!
```

## 👥 Kontributor
* **AbdulGhofarr** - *Pembuat & Pengembang Utama*

---
*Dibuat untuk keperluan Tugas Proyek Pemrograman.*
