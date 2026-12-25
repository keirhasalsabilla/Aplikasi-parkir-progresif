package main

import "fmt"

func main() {
	var (
		plat_nomor        string
		jenis_kendaraan   string
		hari_masuk        string
		hari_keluar       string
		karcis_hilang     string
		kategori_hari     string
		rekap_kondisi     string
		jam_masuk         int
		jam_keluar        int
		hari_menginap     int
		durasi_jam        int
		jumlah_kendaraan  int
		tarif_awal        float64
		tarif_lanjutan    float64
		biaya_parkir      float64
		denda_karcis      float64
		denda_menginap    float64
		total_biaya       float64
		total_penghasilan float64
	)

	total_penghasilan = 0.0
	rekap_kondisi = ""

	fmt.Print("Mau input berapa kendaraan? (minimal 1): ")
	fmt.Scan(&jumlah_kendaraan)
	for jumlah_kendaraan < 1 {
		fmt.Println("Error: jumlah kendaraan minimal 1.")
		fmt.Print("Mau input berapa kendaraan? (minimal 1): ")
		fmt.Scan(&jumlah_kendaraan)
	}

	for i := 1; i <= jumlah_kendaraan; i++ {
		fmt.Println("=== PENGELOLAAN PARKIR PROGRESIF ===")
		fmt.Println("Catatan: semua input menggunakan huruf kecil")

		fmt.Print("Plat nomor (tanpa spasi): ")
		fmt.Scan(&plat_nomor)

		fmt.Print("Jenis kendaraan (motor/mobil/besar, huruf kecil): ")
		fmt.Scan(&jenis_kendaraan)
		for jenis_kendaraan != "motor" && jenis_kendaraan != "mobil" && jenis_kendaraan != "besar" {
			fmt.Println("Error: jenis kendaraan harus motor, mobil, atau besar (huruf kecil).")
			fmt.Print("Jenis kendaraan (motor/mobil/besar, huruf kecil): ")
			fmt.Scan(&jenis_kendaraan)
		}

		fmt.Print("Hari masuk (senin-minggu, huruf kecil): ")
		fmt.Scan(&hari_masuk)
		for hari_masuk != "senin" && hari_masuk != "selasa" && hari_masuk != "rabu" &&
			hari_masuk != "kamis" && hari_masuk != "jumat" && hari_masuk != "sabtu" &&
			hari_masuk != "minggu" {
			fmt.Println("Error: hari masuk tidak valid (gunakan senin-minggu, huruf kecil).")
			fmt.Print("Hari masuk (senin-minggu, huruf kecil): ")
			fmt.Scan(&hari_masuk)
		}

		fmt.Print("Jam masuk (0-23): ")
		fmt.Scan(&jam_masuk)
		for jam_masuk < 0 || jam_masuk > 23 {
			fmt.Println("Error: jam masuk tidak valid (gunakan 0-23).")
			fmt.Print("Jam masuk (0-23): ")
			fmt.Scan(&jam_masuk)
		}

		fmt.Print("Hari keluar (senin-minggu, huruf kecil): ")
		fmt.Scan(&hari_keluar)
		for hari_keluar != "senin" && hari_keluar != "selasa" && hari_keluar != "rabu" &&
			hari_keluar != "kamis" && hari_keluar != "jumat" && hari_keluar != "sabtu" &&
			hari_keluar != "minggu" {
			fmt.Println("Error: hari keluar tidak valid (gunakan senin-minggu, huruf kecil).")
			fmt.Print("Hari keluar (senin-minggu, huruf kecil): ")
			fmt.Scan(&hari_keluar)
		}

		fmt.Print("Jam keluar (0-23): ")
		fmt.Scan(&jam_keluar)
		for jam_keluar < 0 || jam_keluar > 23 {
			fmt.Println("Error: jam keluar tidak valid (gunakan 0-23).")
			fmt.Print("Jam keluar (0-23): ")
			fmt.Scan(&jam_keluar)
		}

		fmt.Print("Menginap berapa hari? (0 = tidak menginap): ")
		fmt.Scan(&hari_menginap)
		for hari_menginap < 0 {
			fmt.Println("Error: jumlah hari menginap tidak boleh negatif.")
			fmt.Print("Menginap berapa hari? (0 = tidak menginap): ")
			fmt.Scan(&hari_menginap)
		}

		fmt.Print("Karcis hilang? (iya/tidak, huruf kecil): ")
		fmt.Scan(&karcis_hilang)
		for karcis_hilang != "iya" && karcis_hilang != "tidak" {
			fmt.Println("Error: masukkan iya atau tidak (huruf kecil).")
			fmt.Print("Karcis hilang? (iya/tidak, huruf kecil): ")
			fmt.Scan(&karcis_hilang)
		}

		durasi_jam = hari_menginap*24 + (jam_keluar - jam_masuk)
		if hari_menginap == 0 && (hari_masuk != hari_keluar || jam_keluar < jam_masuk) {
			durasi_jam = durasi_jam + 24
		}
		if durasi_jam <= 0 {
			durasi_jam = 1
		}

		if hari_keluar == "sabtu" || hari_keluar == "minggu" {
			kategori_hari = "weekend"
		} else {
			kategori_hari = "weekday"
		}

		if jenis_kendaraan == "motor" {
			if kategori_hari == "weekday" {
				tarif_awal = 2000
				tarif_lanjutan = 1000
			} else {
				tarif_awal = 3000
				tarif_lanjutan = 1000
			}
		} else if jenis_kendaraan == "mobil" {
			if kategori_hari == "weekday" {
				tarif_awal = 4000
				tarif_lanjutan = 2000
			} else {
				tarif_awal = 5000
				tarif_lanjutan = 2000
			}
		} else {
			if kategori_hari == "weekday" {
				tarif_awal = 5000
				tarif_lanjutan = 2000
			} else {
				tarif_awal = 6000
				tarif_lanjutan = 2000
			}
		}

		if durasi_jam > 1 {
			biaya_parkir = tarif_awal + float64(durasi_jam-1)*tarif_lanjutan
		} else {
			biaya_parkir = tarif_awal
		}

		if karcis_hilang == "iya" {
			if jenis_kendaraan == "motor" {
				denda_karcis = 5000
			} else if jenis_kendaraan == "mobil" {
				denda_karcis = 6000
			} else {
				denda_karcis = 7000
			}
		} else {
			denda_karcis = 0
		}

		if hari_menginap > 0 {
			denda_menginap = float64(hari_menginap) * 10000
		} else if hari_masuk != hari_keluar {
			denda_menginap = 10000
		} else {
			denda_menginap = 0
		}

		total_biaya = biaya_parkir + denda_karcis + denda_menginap

		fmt.Println("=== STRUK PARKIR ===")
		fmt.Printf("Plat: %s | Kendaraan: %s | Durasi: %d jam (%s) | Menginap: %d hari\n",
			plat_nomor, jenis_kendaraan, durasi_jam, kategori_hari, hari_menginap)
		fmt.Printf("Biaya: Rp%.0f | Denda Karcis: Rp%.0f | Denda Menginap: Rp%.0f\n",
			biaya_parkir, denda_karcis, denda_menginap)
		fmt.Printf("Total Bayar: Rp%.0f\n", total_biaya)

		total_penghasilan = total_penghasilan + total_biaya
		rekap_kondisi = rekap_kondisi + fmt.Sprintf(
			"Kendaraan ke-%d: %s (%s, %d jam, menginap %d hari, %s) = Rp%.0f\n",
			i, plat_nomor, jenis_kendaraan, durasi_jam, hari_menginap, kategori_hari, total_biaya,
		)
	}

	fmt.Println("=== REKAP SEMUA KONDISI ===")
	fmt.Print(rekap_kondisi)
	fmt.Println("Jumlah kendaraan:", jumlah_kendaraan)
	fmt.Printf("Total penghasilan: Rp%.0f\n", total_penghasilan)
	fmt.Println("Program selesai.")
}
