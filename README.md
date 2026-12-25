# Aplikasi Pengelolaan Parkir Kendaraan dengan Tarif Progresif

Aplikasi berbasis teks (CLI) dalam bahasa Go untuk menghitung biaya parkir progresif multi-kendaraan, denda karcis hilang, denda menginap, struk transaksi, serta rekapitulasi pendapatan akhir.

## Cara Menjalankan
```bash
go run main.go
```

## Aturan Input
- Semua input dipisah per variabel dan menggunakan **huruf kecil** (`plat_nomor` tanpa spasi).
- `jumlah_kendaraan` minimal `1` (divalidasi sebelum perulangan `for i := 1; i <= jumlah_kendaraan; i++`).
- Format waktu menggunakan jam bulat `0–23` (`0` = `00.00`).
- Jenis kendaraan: `motor`, `mobil`, `besar`.
- Hari masuk/keluar: `senin`–`minggu` (`kategori_hari` ditentukan dari `hari_keluar`: `sabtu`/`minggu` = `weekend`, lainnya = `weekday`).
- Karcis hilang: `iya` / `tidak`.

## Tarif & Denda
- **Motor:** Weekday `2.000` / `1.000`, Weekend `3.000` / `1.000`, Denda karcis `5.000`
- **Mobil:** Weekday `4.000` / `2.000`, Weekend `5.000` / `2.000`, Denda karcis `6.000`
- **Besar:** Weekday `5.000` / `2.000`, Weekend `6.000` / `2.000`, Denda karcis `7.000`
- **Denda menginap:** `hari_menginap * 10.000` jika `hari_menginap > 0`, `10.000` apabila terjadi pergantian hari (`hari_masuk != hari_keluar`), selain itu `0`.

## Batasan Implementasi
- Harus pakai **huruf kecil** (misalnya `motor`, `senin`, `iya`), kalau huruf kapital nanti dianggap tidak sesuai.
- Di kolom jam dan jumlah hari menginap, kalau tidak sengaja mengetik huruf, program bisa error atau tidak mengulang sesuai harapan.

## Dokumentasi & Struktur
- Kode utama: `main.go`
- Pseudocode & Flowchart: `docs/`

## Informasi Akademik
- Mata Kuliah: Berpikir Komputasional dan Pengenalan Pemrograman
- Kelas: BS1IT-50-REG-05 — Prodi S1 Teknologi Informasi, Telkom University
- Anggota: Keirha Salsabilla Rachman (103032600106), Vanya Annisa Apriliani (103032600142)
