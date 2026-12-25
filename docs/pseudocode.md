```pseudo
Program Parkir_Progresif

kamus
  plat_nomor, jenis_kendaraan, hari_masuk, hari_keluar, karcis_hilang,
  kategori_hari, rekap_kondisi : string
  jam_masuk, jam_keluar, hari_menginap, durasi_jam, jumlah_kendaraan, i : integer
  tarif_awal, tarif_lanjutan, biaya_parkir, denda_karcis, denda_menginap,
  total_biaya, total_penghasilan : real

algoritma
  total_penghasilan <- 0.0
  rekap_kondisi <- ""

  output("Mau input berapa kendaraan? (minimal 1): ")
  input(jumlah_kendaraan)
  while jumlah_kendaraan < 1 do
    output("Error: jumlah kendaraan minimal 1.")
    output("Mau input berapa kendaraan? (minimal 1): ")
    input(jumlah_kendaraan)
  endwhile

  for i <- 1 to jumlah_kendaraan do
    output("=== PENGELOLAAN PARKIR PROGRESIF ===")
    output("Catatan: semua input menggunakan huruf kecil")

    output("Plat nomor (tanpa spasi): ")
    input(plat_nomor)

    output("Jenis kendaraan (motor/mobil/besar, huruf kecil): ")
    input(jenis_kendaraan)
    while jenis_kendaraan != "motor" and jenis_kendaraan != "mobil" and
          jenis_kendaraan != "besar" do
      output("Error: jenis kendaraan harus motor, mobil, atau besar (huruf kecil).")
      output("Jenis kendaraan (motor/mobil/besar, huruf kecil): ")
      input(jenis_kendaraan)
    endwhile

    output("Hari masuk (senin-minggu, huruf kecil): ")
    input(hari_masuk)
    while hari_masuk != "senin" and hari_masuk != "selasa" and hari_masuk != "rabu" and
          hari_masuk != "kamis" and hari_masuk != "jumat" and hari_masuk != "sabtu" and
          hari_masuk != "minggu" do
      output("Error: hari masuk tidak valid (gunakan senin-minggu, huruf kecil).")
      output("Hari masuk (senin-minggu, huruf kecil): ")
      input(hari_masuk)
    endwhile

    output("Jam masuk (0-23): ")
    input(jam_masuk)
    while jam_masuk < 0 or jam_masuk > 23 do
      output("Error: jam masuk tidak valid (gunakan 0-23).")
      output("Jam masuk (0-23): ")
      input(jam_masuk)
    endwhile

    output("Hari keluar (senin-minggu, huruf kecil): ")
    input(hari_keluar)
    while hari_keluar != "senin" and hari_keluar != "selasa" and hari_keluar != "rabu" and
          hari_keluar != "kamis" and hari_keluar != "jumat" and hari_keluar != "sabtu" and
          hari_keluar != "minggu" do
      output("Error: hari keluar tidak valid (gunakan senin-minggu, huruf kecil).")
      output("Hari keluar (senin-minggu, huruf kecil): ")
      input(hari_keluar)
    endwhile

    output("Jam keluar (0-23): ")
    input(jam_keluar)
    while jam_keluar < 0 or jam_keluar > 23 do
      output("Error: jam keluar tidak valid (gunakan 0-23).")
      output("Jam keluar (0-23): ")
      input(jam_keluar)
    endwhile

    output("Menginap berapa hari? (0 = tidak menginap): ")
    input(hari_menginap)
    while hari_menginap < 0 do
      output("Error: jumlah hari menginap tidak boleh negatif.")
      output("Menginap berapa hari? (0 = tidak menginap): ")
      input(hari_menginap)
    endwhile

    output("Karcis hilang? (iya/tidak, huruf kecil): ")
    input(karcis_hilang)
    while karcis_hilang != "iya" and karcis_hilang != "tidak" do
      output("Error: masukkan iya atau tidak (huruf kecil).")
      output("Karcis hilang? (iya/tidak, huruf kecil): ")
      input(karcis_hilang)
    endwhile

    durasi_jam <- hari_menginap * 24 + (jam_keluar - jam_masuk)
    if hari_menginap == 0 and
       (hari_masuk != hari_keluar or jam_keluar < jam_masuk) then
      durasi_jam <- durasi_jam + 24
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

    if durasi_jam > 1 then
      biaya_parkir <- tarif_awal + (durasi_jam - 1) * tarif_lanjutan
    else
      biaya_parkir <- tarif_awal
    endif

    if karcis_hilang == "iya" then
      if jenis_kendaraan == "motor" then
        denda_karcis <- 5000
      else if jenis_kendaraan == "mobil" then
        denda_karcis <- 6000
      else
        denda_karcis <- 7000
      endif
    else
      denda_karcis <- 0
    endif

    if hari_menginap > 0 then
      denda_menginap <- hari_menginap * 10000
    else if hari_masuk != hari_keluar then
      denda_menginap <- 10000
    else
      denda_menginap <- 0
    endif

    total_biaya <- biaya_parkir + denda_karcis + denda_menginap

    output("=== STRUK PARKIR ===")
    output("Plat: ", plat_nomor, " | Kendaraan: ", jenis_kendaraan,
           " | Durasi: ", durasi_jam, " jam (", kategori_hari,
           ") | Menginap: ", hari_menginap, " hari")
    output("Biaya: Rp", biaya_parkir, " | Denda Karcis: Rp", denda_karcis,
           " | Denda Menginap: Rp", denda_menginap)
    output("Total Bayar: Rp", total_biaya)

    total_penghasilan <- total_penghasilan + total_biaya
    rekap_kondisi <- rekap_kondisi + "Kendaraan ke-" + i + ": " + plat_nomor +
                     " (" + jenis_kendaraan + ", " + durasi_jam + " jam, menginap " +
                     hari_menginap + " hari, " + kategori_hari + ") = Rp" +
                     total_biaya + "\n"
  endfor

  output("=== REKAP SEMUA KONDISI ===")
  output(rekap_kondisi)
  output("Jumlah kendaraan: ", jumlah_kendaraan)
  output("Total penghasilan: Rp", total_penghasilan)
  output("Program selesai.")
endprogram
