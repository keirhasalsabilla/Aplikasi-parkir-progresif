```pseudo
Program Parkir_Progresif

kamus
  plat_nomor, jenis_kendaraan, hari_masuk, hari_keluar, kategori_hari, karcis_hilang, ulang : string
  rekap_kondisi : string
  jam_masuk, jam_keluar, durasi_jam, jumlah_kendaraan : integer
  tarif_awal, tarif_lanjutan, biaya_parkir, denda_karcis, denda_menginap, total_biaya, total_penghasilan : real
  valid : boolean

algoritma
  jumlah_kendaraan <- 0
  total_penghasilan <- 0
  rekap_kondisi <- ""
  ulang <- "iya"

  while ulang == "iya" do
    output("=== PENGELOLAAN PARKIR PROGRESIF ===")
    output("Catatan: selalu gunakan huruf kecil saat menginput")
    output("Plat nomor (tanpa spasi, huruf kecil): ")
    input(plat_nomor)

    valid <- false
    while not valid do
      output("Jenis kendaraan (motor/mobil/besar, huruf kecil): ")
      input(jenis_kendaraan)
      if jenis_kendaraan == "motor" or jenis_kendaraan == "mobil" or jenis_kendaraan == "besar" then
        valid <- true
      else
        output("Error: jenis kendaraan harus motor, mobil, atau besar (huruf kecil).")
      endif
    endwhile

    valid <- false
    while not valid do
      output("Hari masuk (senin-minggu, huruf kecil): ")
      input(hari_masuk)
      output("Jam masuk (0-23): ")
      input(jam_masuk)
      output("Hari keluar (senin-minggu, huruf kecil): ")
      input(hari_keluar)
      output("Jam keluar (0-23): ")
      input(jam_keluar)

      if (hari_masuk == "senin" or hari_masuk == "selasa" or hari_masuk == "rabu" or
          hari_masuk == "kamis" or hari_masuk == "jumat" or hari_masuk == "sabtu" or hari_masuk == "minggu") and
         (hari_keluar == "senin" or hari_keluar == "selasa" or hari_keluar == "rabu" or
          hari_keluar == "kamis" or hari_keluar == "jumat" or hari_keluar == "sabtu" or hari_keluar == "minggu") and
         (jam_masuk >= 0 and jam_masuk <= 23) and (jam_keluar >= 0 and jam_keluar <= 23) then
        valid <- true
      else
        output("Error: nama hari (huruf kecil) atau jam (0-23) tidak valid.")
      endif
    endwhile

    valid <- false
    while not valid do
      output("Karcis hilang? (iya/tidak, huruf kecil): ")
      input(karcis_hilang)
      if karcis_hilang == "iya" or karcis_hilang == "tidak" then
        valid <- true
      else
        output("Error: masukkan iya atau tidak (huruf kecil).")
      endif
    endwhile

    if hari_masuk == hari_keluar and jam_keluar >= jam_masuk then
      durasi_jam <- jam_keluar - jam_masuk
    else
      durasi_jam <- (24 - jam_masuk) + jam_keluar
    endif

    if durasi_jam <= 0 then
      durasi_jam <- 1
    endif

    if hari_keluar == "sabtu" or hari_keluar == "minggu" then
      kategori_hari <- "weekend"
    else
      kategori_hari <- "weekday"
    endif

    if jenis_kendaraan == "motor" then
      if kategori_hari == "weekday" then
        tarif_awal <- 2000
        tarif_lanjutan <- 1000
      else
        tarif_awal <- 3000
        tarif_lanjutan <- 1000
      endif
    else if jenis_kendaraan == "mobil" then
      if kategori_hari == "weekday" then
        tarif_awal <- 4000
        tarif_lanjutan <- 2000
      else
        tarif_awal <- 5000
        tarif_lanjutan <- 2000
      endif
    else
      if kategori_hari == "weekday" then
        tarif_awal <- 5000
        tarif_lanjutan <- 2000
      else
        tarif_awal <- 6000
        tarif_lanjutan <- 2000
      endif
    endif

    biaya_parkir <- tarif_awal
    if durasi_jam > 1 then
      biaya_parkir <- tarif_awal + ((durasi_jam - 1) * tarif_lanjutan)
    endif

    denda_karcis <- 0
    if karcis_hilang == "iya" then
      if jenis_kendaraan == "motor" then
        denda_karcis <- 5000
      else if jenis_kendaraan == "mobil" then
        denda_karcis <- 6000
      else
        denda_karcis <- 7000
      endif
    endif

    denda_menginap <- 0
    if hari_masuk != hari_keluar or durasi_jam > 12 then
      denda_menginap <- 10000
    endif

    total_biaya <- biaya_parkir + denda_karcis + denda_menginap

    output("=== STRUK PARKIR ===")
    output("Plat: ", plat_nomor, " | Kendaraan: ", jenis_kendaraan, " | Durasi: ", durasi_jam, " jam (", kategori_hari, ")")
    output("Biaya: Rp", biaya_parkir, " | Denda Karcis: Rp", denda_karcis, " | Denda Menginap: Rp", denda_menginap)
    output("Total Bayar: Rp", total_biaya)

    jumlah_kendaraan <- jumlah_kendaraan + 1
    total_penghasilan <- total_penghasilan + total_biaya
    rekap_kondisi <- rekap_kondisi + "Kendaraan ke-" + jumlah_kendaraan + ": " +
                     plat_nomor + " (" + jenis_kendaraan + ", " + durasi_jam +
                     " jam, " + kategori_hari + ") = Rp" + total_biaya + "\n"

    valid <- false
    while not valid do
      output("Input ulang? (iya/tidak): ")
      input(ulang)
      if ulang == "iya" or ulang == "tidak" then
        valid <- true
      else
        output("Error: masukkan iya atau tidak.")
      endif
    endwhile
  endwhile

  output("=== REKAP SEMUA KONDISI ===")
  output(rekap_kondisi)
  output("Jumlah kendaraan: ", jumlah_kendaraan)
  output("Total penghasilan: Rp", total_penghasilan)
  output("Program selesai.")
endprogram
