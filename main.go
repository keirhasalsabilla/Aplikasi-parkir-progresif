package main

import "fmt"

func main() {
	jumlah_kendaraan := 0
	total_penghasilan := 0.0
	rekap_kondisi := ""
	ulang := "iya"

	for ulang == "iya" {
		var plat_nomor, jenis_kendaraan, hari_masuk, hari_keluar, karcis_hilang string
		var jam_masuk, jam_keluar, hari_menginap int

		fmt.Println("\n=== PENGELOLAAN PARKIR PROGRESIF ===")
		fmt.Println("Catatan: selalu gunakan huruf kecil saat menginput")

		fmt.Print("Plat nomor (tanpa spasi, huruf kecil): ")
		fmt.Scan(&plat_nomor)

		for {
			fmt.Print("Jenis kendaraan (motor/mobil/besar, huruf kecil): ")
			fmt.Scan(&jenis_kendaraan)
			if jenis_kendaraan == "motor" || jenis_kendaraan == "mobil" || jenis_kendaraan == "besar" {
				break
			}
			fmt.Println("Error: jenis kendaraan harus motor, mobil, atau besar (huruf kecil).")
		}

		for {
			fmt.Print("Hari masuk (senin-minggu, huruf kecil): ")
			fmt.Scan(&hari_masuk)
			if hari_masuk == "senin" || hari_masuk == "selasa" || hari_masuk == "rabu" ||
				hari_masuk == "kamis" || hari_masuk == "jumat" || hari_masuk == "sabtu" || hari_masuk == "minggu" {
				break
			}
			fmt.Println("Error: hari masuk tidak valid (gunakan senin-minggu, huruf kecil).")
		}

		for {
			fmt.Print("Jam masuk (0-23): ")
			fmt.Scan(&jam_masuk)
			if jam_masuk >= 0 && jam_masuk <= 23 {
				break
			}
			fmt.Println("Error: jam masuk tidak valid (gunakan 0-23).")
		}

		for {
			fmt.Print("Hari keluar (senin-minggu, huruf kecil): ")
			fmt.Scan(&hari_keluar)
			if hari_keluar == "senin" || hari_keluar == "selasa" || hari_keluar == "rabu" ||
				hari_keluar == "kamis" || hari_keluar == "jumat" || hari_keluar == "sabtu" || hari_keluar == "minggu" {
				break
			}
			fmt.Println("Error: hari keluar tidak valid (gunakan senin-minggu, huruf kecil).")
		}

		for {
			fmt.Print("Jam keluar (0-23): ")
			fmt.Scan(&jam_keluar)
			if jam_keluar >= 0 && jam_keluar <= 23 {
				break
			}
			fmt.Println("Error: jam keluar tidak valid (gunakan 0-23).")
		}

		for {
			fmt.Print("Menginap berapa hari? (0 = tidak menginap): ")
			fmt.Scan(&hari_menginap)
			if hari_menginap >= 0 {
				break
			}
			fmt.Println("Error: jumlah hari menginap tidak boleh negatif.")
		}

		for {
			fmt.Print("Karcis hilang? (iya/tidak, huruf kecil): ")
			fmt.Scan(&karcis_hilang)
			if karcis_hilang == "iya" || karcis_hilang == "tidak" {
				break
			}
			fmt.Println("Error: masukkan iya atau tidak (huruf kecil).")
		}

		durasi_jam := 0
		if hari_menginap > 0 {
			durasi_jam = hari_menginap*24 + (jam_keluar - jam_masuk)
			if durasi_jam <= 0 {
				durasi_jam = hari_menginap * 24
			}
		} else {
			if hari_masuk == hari_keluar && jam_keluar >= jam_masuk {
				durasi_jam = jam_keluar - jam_masuk
			} else {
				durasi_jam = (24 - jam_masuk) + jam_keluar
			}
			if durasi_jam <= 0 {
				durasi_jam = 1
			}
		}

		kategori_hari := "weekday"
		if hari_keluar == "sabtu" || hari_keluar == "minggu" {
			kategori_hari = "weekend"
		}

		var tarif_awal, tarif_lanjutan float64
		if jenis_kendaraan == "motor" {
			if kategori_hari == "weekday" {
				tarif_awal, tarif_lanjutan = 2000, 1000
			} else {
				tarif_awal, tarif_lanjutan = 3000, 1000
			}
		} else if jenis_kendaraan == "mobil" {
			if kategori_hari == "weekday" {
				tarif_awal, tarif_lanjutan = 4000, 2000
			} else {
				tarif_awal, tarif_lanjutan = 5000, 2000
			}
		} else {
			if kategori_hari == "weekday" {
				tarif_awal, tarif_lanjutan = 5000, 2000
			} else {
				tarif_awal, tarif_lanjutan = 6000, 2000
			}
		}

		biaya_parkir := tarif_awal
		if durasi_jam > 1 {
			biaya_parkir = tarif_awal + float64(durasi_jam-1)*tarif_lanjutan
		}

		denda_karcis := 0.0
		if karcis_hilang == "iya" {
			if jenis_kendaraan == "motor" {
				denda_karcis = 5000
			} else if jenis_kendaraan == "mobil" {
				denda_karcis = 6000
			} else {
				denda_karcis = 7000
			}
		}

		denda_menginap := 0.0
		if hari_menginap > 0 {
			denda_menginap = float64(hari_menginap) * 10000
		} else if hari_masuk != hari_keluar || durasi_jam > 12 {
			denda_menginap = 10000
		}

		total_biaya := biaya_parkir + denda_karcis + denda_menginap

		fmt.Println("=== STRUK PARKIR ===")
		fmt.Printf("Plat: %s | Kendaraan: %s | Durasi: %d jam (%s) | Menginap: %d hari\n", plat_nomor, jenis_kendaraan, durasi_jam, kategori_hari, hari_menginap)
		fmt.Printf("Biaya: Rp%.0f | Denda Karcis: Rp%.0f | Denda Menginap: Rp%.0f\n", biaya_parkir, denda_karcis, denda_menginap)
		fmt.Printf("Total Bayar: Rp%.0f\n", total_biaya)

		jumlah_kendaraan++
		total_penghasilan += total_biaya
		rekap_kondisi += fmt.Sprintf("Kendaraan ke-%d: %s (%s, %d jam, menginap %d hari, %s) = Rp%.0f\n",
			jumlah_kendaraan, plat_nomor, jenis_kendaraan, durasi_jam, hari_menginap, kategori_hari, total_biaya)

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
	fmt.Print(rekap_kondisi)
	fmt.Printf("Jumlah kendaraan: %d\n", jumlah_kendaraan)
	fmt.Printf("Total penghasilan: Rp%.0f\n", total_penghasilan)
	fmt.Println("Program selesai.")
}
