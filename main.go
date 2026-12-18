package main

import "fmt"

func hariValid(h string) bool {
	return h == "senin" || h == "selasa" || h == "rabu" ||
		h == "kamis" || h == "jumat" || h == "sabtu" || h == "minggu"
}

func main() {
	jumlahKendaraan := 0
	totalPenghasilan := 0.0
	rekapKondisi := ""
	ulang := "iya"

	for ulang == "iya" {
		var platNomor, jenisKendaraan, hariMasuk, hariKeluar, karcisHilang string
		var jamMasuk, jamKeluar int

		fmt.Println("\n=== PENGELOLAAN PARKIR PROGRESIF ===")
		fmt.Println("Catatan: selalu gunakan huruf kecil saat menginput")

		fmt.Print("Plat nomor (tanpa spasi, huruf kecil): ")
		fmt.Scan(&platNomor)

		for {
			fmt.Print("Jenis kendaraan (motor/mobil/besar, huruf kecil): ")
			fmt.Scan(&jenisKendaraan)
			if jenisKendaraan == "motor" || jenisKendaraan == "mobil" || jenisKendaraan == "besar" {
				break
			}
			fmt.Println("Error: jenis kendaraan harus motor, mobil, atau besar (huruf kecil).")
		}

		for {
			fmt.Print("Hari masuk (senin-minggu, huruf kecil): ")
			fmt.Scan(&hariMasuk)

			fmt.Print("Jam masuk (0-23): ")
			fmt.Scan(&jamMasuk)

			fmt.Print("Hari keluar (senin-minggu, huruf kecil): ")
			fmt.Scan(&hariKeluar)

			fmt.Print("Jam keluar (0-23): ")
			fmt.Scan(&jamKeluar)

			if hariValid(hariMasuk) && hariValid(hariKeluar) &&
				jamMasuk >= 0 && jamMasuk <= 23 && jamKeluar >= 0 && jamKeluar <= 23 {
				break
			}
			fmt.Println("Error: nama hari (huruf kecil) atau jam (0-23) tidak valid.")
		}

		for {
			fmt.Print("Karcis hilang? (iya/tidak, huruf kecil): ")
			fmt.Scan(&karcisHilang)
			if karcisHilang == "iya" || karcisHilang == "tidak" {
				break
			}
			fmt.Println("Error: masukkan iya atau tidak (huruf kecil).")
		}

		durasiJam := 0
		if hariMasuk == hariKeluar && jamKeluar >= jamMasuk {
			durasiJam = jamKeluar - jamMasuk
		} else {
			durasiJam = (24 - jamMasuk) + jamKeluar
		}
		if durasiJam <= 0 {
			durasiJam = 1
		}

		kategoriHari := "weekday"
		if hariKeluar == "sabtu" || hariKeluar == "minggu" {
			kategoriHari = "weekend"
		}

		var tarifAwal, tarifLanjutan float64
		if jenisKendaraan == "motor" {
			if kategoriHari == "weekday" {
				tarifAwal, tarifLanjutan = 2000, 1000
			} else {
				tarifAwal, tarifLanjutan = 3000, 1000
			}
		} else if jenisKendaraan == "mobil" {
			if kategoriHari == "weekday" {
				tarifAwal, tarifLanjutan = 4000, 2000
			} else {
				tarifAwal, tarifLanjutan = 5000, 2000
			}
		} else {
			if kategoriHari == "weekday" {
				tarifAwal, tarifLanjutan = 5000, 2000
			} else {
				tarifAwal, tarifLanjutan = 6000, 2000
			}
		}

		biayaParkir := tarifAwal
		if durasiJam > 1 {
			biayaParkir = tarifAwal + float64(durasiJam-1)*tarifLanjutan
		}

		dendaKarcis := 0.0
		if karcisHilang == "iya" {
			if jenisKendaraan == "motor" {
				dendaKarcis = 5000
			} else if jenisKendaraan == "mobil" {
				dendaKarcis = 6000
			} else {
				dendaKarcis = 7000
			}
		}

		dendaMenginap := 0.0
		if hariMasuk != hariKeluar || durasiJam > 12 {
			dendaMenginap = 10000
		}

		totalBiaya := biayaParkir + dendaKarcis + dendaMenginap

		fmt.Println("=== STRUK PARKIR ===")
		fmt.Printf("Plat: %s | Kendaraan: %s | Durasi: %d jam (%s)\n", platNomor, jenisKendaraan, durasiJam, kategoriHari)
		fmt.Printf("Biaya: Rp%.0f | Denda Karcis: Rp%.0f | Denda Menginap: Rp%.0f\n", biayaParkir, dendaKarcis, dendaMenginap)
		fmt.Printf("Total Bayar: Rp%.0f\n", totalBiaya)

		jumlahKendaraan++
		totalPenghasilan += totalBiaya
		rekapKondisi += fmt.Sprintf("Kendaraan ke-%d: %s (%s, %d jam, %s) = Rp%.0f\n",
			jumlahKendaraan, platNomor, jenisKendaraan, durasiJam, kategoriHari, totalBiaya)

		for {
			fmt.Print("Input ulang? (iya/tidak): ")
			fmt.Scan(&ulang)
			if ulang == "iya" || ulang == "tidak" {
				break
			}
			fmt.Println("Error: masukkan iya atau tidak.")
		}
	}

	fmt.Println("\n=== REKAP SEMUA KONDISI ===")
	fmt.Print(rekapKondisi)
	fmt.Printf("Jumlah kendaraan: %d\n", jumlahKendaraan)
	fmt.Printf("Total penghasilan: Rp%.0f\n", totalPenghasilan)
	fmt.Println("Program selesai.")
}
