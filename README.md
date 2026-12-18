# Aplikasi Pengelolaan Parkir Kendaraan dengan Tarif Progresif

Proyek mata kuliah pemrograman berbasis **Go** untuk menghitung biaya parkir progresif, denda karcis hilang, denda menginap, serta rekap pendapatan akhir.

## Aturan Input
- Input dipisah per variabel dan menggunakan **huruf kecil**.
- Format waktu menggunakan jam bulat **0–23** (`0` = 00.00).
- Jenis kendaraan: `motor`, `mobil`, `besar`.

## Tarif & Denda
- **Motor:** Weekday 2.000 / 1.000, Weekend 3.000 / 1.000, Denda karcis 5.000
- **Mobil:** Weekday 4.000 / 2.000, Weekend 5.000 / 2.000, Denda karcis 6.000
- **Besar:** Weekday 5.000 / 2.000, Weekend 6.000 / 2.000, Denda karcis 7.000
- **Denda menginap:** 10.000 (jika beda hari atau durasi > 12 jam)

## Keterbatasan Sistem
- Belum mendeteksi parkir lintas minggu karena hanya menerima nama hari dan jam `0–23` tanpa tanggal/timestamp.

## Dokumentasi
- Pseudocode: `docs/pseudocode.md`
- Flowchart: 
