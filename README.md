# Aplikasi Pengelolaan Parkir Kendaraan dengan Tarif Progresif

Program berbasis teks (CLI) dengan bahasa Go untuk menghitung biaya parkir progresif beberapa kendaraan, denda karcis hilang, denda menginap, cetak struk, serta rekapitulasi pendapatan akhir.

## Cara Menjalankan
```bash
go run main.go
```

## Aturan Input
- Semua input dipisah per variabel dan memakai **huruf kecil** (`plat_nomor` tanpa spasi).
- `jumlah_kendaraan` minimal `1` (dicek sebelum perulangan `for i := 1; i <= jumlah_kendaraan; i++`).
- Format jam memakai angka bulat `0–23` (`0` = `00.00`).
- Jenis kendaraan: `motor`, `mobil`, `besar`.
- Hari masuk dan keluar: `senin`–`minggu` (`kategori_hari` diambil dari `hari_keluar`: `sabtu`/`minggu` = `weekend`, selain itu = `weekday`).
- Karcis hilang: `iya` atau `tidak`.

## Tarif & Denda
- **Motor:** Weekday `2.000` / `1.000`, Weekend `3.000` / `1.000`, Denda karcis `5.000`
- **Mobil:** Weekday `4.000` / `2.000`, Weekend `5.000` / `2.000`, Denda karcis `6.000`
- **Besar:** Weekday `5.000` / `2.000`, Weekend `6.000` / `2.000`, Denda karcis `7.000`
- **Denda menginap:** `hari_menginap * 10.000` jika `hari_menginap > 0`, `10.000` bila terjadi pergantian hari (`hari_masuk != hari_keluar`), selain itu `0`.

## Batasan Implementasi
- Input masih peka huruf besar/kecil, jadi harus konsisten memakai huruf kecil.
- Pada kolom angka (jam dan jumlah hari menginap), input yang keliru berupa huruf belum ditangani secara khusus sehingga alur pembacaannya bisa kurang sesuai.

## Dokumentasi & Struktur
- Kode utama: `main.go`
- Pseudocode: `docs/pseudocode.md`
- Flowchart: `docs/Flowchart_Parkir_Progresif_Final.svg`

## Informasi Akademik
- Mata Kuliah: Berpikir Komputasional dan Pengenalan Pemrograman
- Kelas: BS1IT-50-REG-05 — S1 Teknologi Informasi, Telkom University
- Anggota: Keirha Salsabilla Rachman (103032600106), Vanya Annisa Apriliani (103032600142)
