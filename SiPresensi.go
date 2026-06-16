package main

import "fmt"

const NMAX = 1000

type Mahasiswa struct {
	NIM, Nama, Kelas string
	TotalHadir, TotalIzin, TotalSakit, TotalAlpa int
}

type Jadwal struct {
	KodeJadwal, MataKuliah, Hari, Jam, Ruangan string
}

type Kehadiran struct {
	NIM, KodeJadwal, Status string
	Pertemuan int
}

type arrayMahasiswa [NMAX]Mahasiswa
type arrayJadwal [NMAX]Jadwal
type arrayKehadiran [NMAX]Kehadiran

func main() {
	var dataMahasiswa arrayMahasiswa
	var dataJadwal arrayJadwal
	var dataKehadiran arrayKehadiran
	
	var jumlahMahasiswa, jumlahJadwal, jumlahKehadiran, role, pilihan int
	var login bool
	var lanjut string

	login = true

	for login != false {

		fmt.Println("====================================================")
		fmt.Println("            LOGIN SIPRESENSI")
		fmt.Println("====================================================")
		fmt.Println("1. 👨‍🏫 Dosen")
		fmt.Println("2. 👨‍💼 Staff Administrasi")
		fmt.Println("0. 🚪 Keluar")
		fmt.Println("====================================================")
		fmt.Print("Masukkan pilihan : ")
		fmt.Scan(&role)

		if role == 1 {

			pilihan = -1

			for pilihan != 0 {

				fmt.Println("====================================================")
				fmt.Println("            MENU DOSEN")
				fmt.Println("====================================================")
				fmt.Println("1. 👨‍🎓 Tampilkan Mahasiswa")
				fmt.Println("2. 🔍 Cari Mahasiswa")
				fmt.Println("3. 📊 Urutkan Mahasiswa")
				fmt.Println("4.  ✍️ Input Kehadiran")
				fmt.Println("5. 📋 Tampilkan Kehadiran")
				fmt.Println("6. 📈 Statistik Kehadiran")
				fmt.Println("0. 🚪 Logout")
				fmt.Println("====================================================")
				
				fmt.Print("Masukkan pilihan : ")
				fmt.Scan(&pilihan)

				if pilihan == 1 {
					tampilMahasiswa(dataMahasiswa, jumlahMahasiswa)

				} else if pilihan == 2 {
					menuCari(dataMahasiswa, jumlahMahasiswa, dataKehadiran, jumlahKehadiran)

				} else if pilihan == 3 {
					menuSort(&dataMahasiswa, jumlahMahasiswa)

				} else if pilihan == 4 {
					tambahKehadiran(&dataKehadiran, &jumlahKehadiran, &dataMahasiswa, jumlahMahasiswa)

				} else if pilihan == 5 {
					tampilKehadiran(dataKehadiran, jumlahKehadiran)

				} else if pilihan == 6 {
					statistikKehadiran(dataMahasiswa, jumlahMahasiswa)

				} else if pilihan == 0 {
					fmt.Println("Logout berhasil")

				} else {
					fmt.Println("Menu tidak tersedia")
				}

				fmt.Println("Tekan lanjut lalu enter...")
				fmt.Scan(&lanjut)
			}

		} else if role == 2 {

			pilihan = -1

			for pilihan != 0 {

				fmt.Println("====================================================")
				fmt.Println("       MENU STAFF ADMINISTRASI")
				fmt.Println("====================================================")
				fmt.Println("1. ➕ Tambah Mahasiswa")
				fmt.Println("2. 👨‍🎓 Tampilkan Mahasiswa")
				fmt.Println("3. ✏️ Ubah Mahasiswa")
				fmt.Println("4. 🗑️ Hapus Mahasiswa")
				fmt.Println("5. 📅 Tambah Jadwal")
				fmt.Println("6. 🕒 Tampilkan Jadwal")
				fmt.Println("0. 🚪 Logout")				
				fmt.Println("====================================================")

				fmt.Print("Masukkan pilihan : ")
				fmt.Scan(&pilihan)

				if pilihan == 1 {
					tambahMahasiswa(&dataMahasiswa, &jumlahMahasiswa)
					
				} else if pilihan == 2 {
					tampilMahasiswa(dataMahasiswa, jumlahMahasiswa)

				} else if pilihan == 3 {
					ubahMahasiswa(&dataMahasiswa, jumlahMahasiswa)

				} else if pilihan == 4 {
					hapusMahasiswa(&dataMahasiswa, &jumlahMahasiswa)

				} else if pilihan == 5 {
					tambahJadwal(&dataJadwal, &jumlahJadwal)

				} else if pilihan == 6 {
					tampilJadwal(dataJadwal,jumlahJadwal)

				} else if pilihan == 0 {
					fmt.Println("Logout berhasil")

				} else {
					fmt.Println("Menu tidak tersedia")
				}

				fmt.Println("Tekan lanjut lalu enter...")
				fmt.Scan(&lanjut)
			}

		} else if role == 0 {

			login = false
			fmt.Println("Terima kasih menggunakan SiPresensi")

		} else {
			fmt.Println("Pilihan tidak tersedia")
		}
	}
}


func tambahMahasiswa(data *arrayMahasiswa, jumlah *int) {
	var nim, nama, kelas string

	fmt.Println("====================================================")
	fmt.Println("TAMBAH MAHASISWA")
	fmt.Println("====================================================")

	fmt.Print("Masukkan NIM   : ")
	fmt.Scan(&nim)
	
	if cariNIM(*data, *jumlah, nim) {
		fmt.Println("NIM sudah terdaftar")
	
	} else {
		fmt.Print("Masukkan Nama  : ")
		fmt.Scan(&nama)

		fmt.Print("Masukkan Kelas : ")
		fmt.Scan(&kelas)

		data[*jumlah].NIM = nim
		data[*jumlah].Nama = nama
		data[*jumlah].Kelas = kelas

		data[*jumlah].TotalHadir = 0
		data[*jumlah].TotalIzin = 0
		data[*jumlah].TotalSakit = 0
		data[*jumlah].TotalAlpa = 0

		*jumlah = *jumlah + 1

		fmt.Println("Data berhasil ditambahkan")
	}
}

func cariNIM(data arrayMahasiswa, jumlah int, nim string) bool {
	var i int
	var ditemukan bool

	ditemukan = false

	for i = 0; i < jumlah; i++ {
		if data[i].NIM == nim {
			ditemukan = true
		}
	}

	return ditemukan
}

func tampilMahasiswa(data arrayMahasiswa, jumlah int) {
	var i int
	
	fmt.Println("====================================================")
	fmt.Println("DATA MAHASISWA")
	fmt.Println("====================================================")

	for i = 0; i < jumlah; i++ {

		fmt.Println("Data Ke -", i+1)
		fmt.Println("NIM         :", data[i].NIM)
		fmt.Println("Nama        :", data[i].Nama)
		fmt.Println("Kelas       :", data[i].Kelas)
		fmt.Println("Total Hadir :", data[i].TotalHadir)
		fmt.Println("Total Izin  :", data[i].TotalIzin)
		fmt.Println("Total Sakit :", data[i].TotalSakit)
		fmt.Println("Total Alpa  :", data[i].TotalAlpa)

		fmt.Println("----------------------------------------------------")
		
	}
}

func ubahMahasiswa(data *arrayMahasiswa, jumlah int) {
	var nim, namaBaru, kelasBaru string
	var i int
	var ketemu bool

	ketemu = false

	fmt.Print("Masukkan NIM : ")
	fmt.Scan(&nim)

	for i = 0; i < jumlah; i++ {

		if data[i].NIM == nim {

			ketemu = true

			fmt.Print("Nama Baru  : ")
			fmt.Scan(&namaBaru)

			fmt.Print("Kelas Baru : ")
			fmt.Scan(&kelasBaru)

			data[i].Nama = namaBaru
			data[i].Kelas = kelasBaru
		}
	}

	if ketemu {
		fmt.Println("Data berhasil diubah")
	} else {
		fmt.Println("Data tidak ditemukan")
	}
}

func hapusMahasiswa(data *arrayMahasiswa, jumlah *int) {
	var nim string
	var i, j int
	var ketemu bool

	ketemu = false

	fmt.Print("Masukkan NIM : ")
	fmt.Scan(&nim)

	for i = 0; i < *jumlah; i++ {

		if data[i].NIM == nim {

			ketemu = true

			for j = i; j < *jumlah-1; j++ {
				data[j] = data[j+1]
			}

			*jumlah = *jumlah - 1
		}
	}

	if ketemu {
		fmt.Println("Data berhasil dihapus")
	} else {
		fmt.Println("Data tidak ditemukan")
	}
}

func menuCari( dataMahasiswa arrayMahasiswa, jumlahMahasiswa int, dataKehadiran arrayKehadiran, jumlahKehadiran int) {
	var pilih int

	fmt.Println("====================================================")
	fmt.Println("MENU PENCARIAN")
	fmt.Println("====================================================")
	fmt.Println("1. 📋 Sequential Search (Status Kehadiran)")
	fmt.Println("2. ⚡ Binary Search (NIM)")
	fmt.Println("0. 🔙 Kembali")

	fmt.Print("Pilih : ")
	fmt.Scan(&pilih)

	if pilih == 1 {

		cariStatusSequential(dataMahasiswa, jumlahMahasiswa, dataKehadiran, jumlahKehadiran)

	} else if pilih == 2 {

		cariMahasiswaBinary(dataMahasiswa, jumlahMahasiswa)
	}
}

func cariStatusSequential(dataMahasiswa arrayMahasiswa, jumlahMahasiswa int, dataKehadiran arrayKehadiran, jumlahKehadiran int) {
	var status string
	var i, j int
	var ketemu bool

	fmt.Print("Masukkan status (hadir/izin/sakit/alpa) : ")
	fmt.Scan(&status)

	ketemu = false

	fmt.Println("====================================================")
	fmt.Println("HASIL PENCARIAN")
	fmt.Println("====================================================")

	for i = 0; i < jumlahKehadiran; i++ {

		if dataKehadiran[i].Status == status {

			ketemu = true

			for j = 0; j < jumlahMahasiswa; j++ {

				if dataMahasiswa[j].NIM == dataKehadiran[i].NIM {

					fmt.Println("NIM       :", dataMahasiswa[j].NIM)
					fmt.Println("Nama      :", dataMahasiswa[j].Nama)
					fmt.Println("Kelas     :", dataMahasiswa[j].Kelas)
					fmt.Println("Pertemuan :", dataKehadiran[i].Pertemuan)
					fmt.Println("Status    :", dataKehadiran[i].Status)

					fmt.Println("----------------------------------------------------")
				}
			}
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan")
	}
}

func cariMahasiswaBinary(data arrayMahasiswa, jumlah int) {
	var temp arrayMahasiswa
	var nim string
	var i, left, right, mid int
	var ketemu bool

	for i = 0; i < jumlah; i++ {
		temp[i] = data[i]
	}

	selectionSortNIM(&temp, jumlah)

	fmt.Print("Masukkan NIM : ")
	fmt.Scan(&nim)

	left = 0
	right = jumlah - 1
	ketemu = false

	for left <= right && !ketemu {

		mid = (left + right) / 2

		if temp[mid].NIM == nim {

			ketemu = true

			fmt.Println("Data ditemukan")
			fmt.Println("NIM   :", temp[mid].NIM)
			fmt.Println("Nama  :", temp[mid].Nama)
			fmt.Println("Kelas :", temp[mid].Kelas)

		} else if nim < temp[mid].NIM {

			right = mid - 1

		} else {

			left = mid + 1
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan")
	}
}

func selectionSortNIM(data *arrayMahasiswa, jumlah int) {
	var i, j, idx int
	var temp Mahasiswa

	for i = 0; i < jumlah-1; i++ {
		idx = i

		for j = i + 1; j < jumlah; j++ {
			if data[j].NIM < data[idx].NIM {
				idx = j
			}
		}

		temp = data[i]
		data[i] = data[idx]
		data[idx] = temp
	}
}

func menuSort(data *arrayMahasiswa,jumlah int) {
	var pilih int

	fmt.Println("====================================================")
	fmt.Println("MENU SORTING")
	fmt.Println("====================================================")

	fmt.Println("1. 🔤 Selection Sort (Nama)")
	fmt.Println("2. 📉 Insertion Sort (Alpa)")
	fmt.Println("0. 🔙 Kembali")

	fmt.Print("Pilih : ")
	fmt.Scan(&pilih)

	if pilih == 1 {

		selectionSortNama(data,jumlah)

		tampilMahasiswa(*data, jumlah)

	} else if pilih == 2 {

		insertionSortAlpa(data, jumlah)

		tampilMahasiswa(*data, jumlah)
	}
}

func selectionSortNama(data *arrayMahasiswa,jumlah int) {
	var i, j, idx int
	var temp Mahasiswa

	for i = 0; i < jumlah-1; i++ {
		idx = i

		for j = i + 1; j < jumlah; j++ {
			if data[j].Nama < data[idx].Nama {
				idx = j
			}
		}

		temp = data[i]
		data[i] = data[idx]
		data[idx] = temp
	}

	fmt.Println("Data berhasil diurutkan berdasarkan nama")
}

func insertionSortAlpa(data *arrayMahasiswa,jumlah int) {
	var key Mahasiswa
	var i, j int

	for i = 1; i < jumlah; i++ {
		key = data[i]
		j = i - 1

		for j >= 0 && data[j].TotalAlpa < key.TotalAlpa {
			data[j+1] = data[j]
			j--
		}

		data[j+1] = key
	}

	fmt.Println("Data berhasil diurutkan berdasarkan total alpa")
}

func tambahJadwal(data *arrayJadwal,jumlah *int) {
	var kode, mk, hari, jam, ruangan string

	fmt.Print("Kode Jadwal : ")
	fmt.Scan(&kode)

	fmt.Print("Mata Kuliah : ")
	fmt.Scan(&mk)

	fmt.Print("Hari        : ")
	fmt.Scan(&hari)

	fmt.Print("Jam         : ")
	fmt.Scan(&jam)

	fmt.Print("Ruangan     : ")
	fmt.Scan(&ruangan)

	data[*jumlah].KodeJadwal = kode
	data[*jumlah].MataKuliah = mk
	data[*jumlah].Hari = hari
	data[*jumlah].Jam = jam
	data[*jumlah].Ruangan = ruangan

	*jumlah = *jumlah + 1

	fmt.Println("Jadwal berhasil ditambahkan")
}

func tampilJadwal(data arrayJadwal, jumlah int) {
	var i int

	fmt.Println("====================================================")
	fmt.Println("DATA JADWAL")
	fmt.Println("====================================================")

	for i = 0; i < jumlah; i++ {

		fmt.Println("Data Ke -", i+1)
		fmt.Println("Kode Jadwal :", data[i].KodeJadwal)
		fmt.Println("Mata Kuliah :", data[i].MataKuliah)
		fmt.Println("Hari        :", data[i].Hari)
		fmt.Println("Jam         :", data[i].Jam)
		fmt.Println("Ruangan     :", data[i].Ruangan)

		fmt.Println("----------------------------------------------------")
	}
}

func tambahKehadiran(log *arrayKehadiran, jumlahLog *int, mahasiswa *arrayMahasiswa, jumlahMhs int) {
	var nim, kode, status string
	var i, pertemuan, pilihan int
	var ditemukan bool

	fmt.Print("Masukkan NIM : ")
	fmt.Scan(&nim)

	ditemukan = false

	for i = 0; i < jumlahMhs; i++ {
		if mahasiswa[i].NIM == nim {
			ditemukan = true
		}
	}

	if ditemukan {

		fmt.Print("Masukkan Kode Jadwal : ")
		fmt.Scan(&kode)

		fmt.Print("Masukkan Pertemuan   : ")
		fmt.Scan(&pertemuan)

		fmt.Println("Pilih Status Kehadiran")
		fmt.Println("1. 😀 Hadir")
		fmt.Println("2. 📝 Izin")
		fmt.Println("3. 🏥 Sakit")
		fmt.Println("4. 🏃 Alpa")
		fmt.Print("Pilihan : ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			status = "hadir"
		} else if pilihan == 2 {
			status = "izin"
		} else if pilihan == 3 {
			status = "sakit"
		} else if pilihan == 4 {
			status = "alpa"
		} else {
			fmt.Println("Pilihan tidak valid!")
		}

		log[*jumlahLog].NIM = nim
		log[*jumlahLog].KodeJadwal = kode
		log[*jumlahLog].Pertemuan = pertemuan
		log[*jumlahLog].Status = status

		*jumlahLog = *jumlahLog + 1

		for i = 0; i < jumlahMhs; i++ {

			if mahasiswa[i].NIM == nim {

				if status == "hadir" {
					mahasiswa[i].TotalHadir++

				} else if status == "izin" {
					mahasiswa[i].TotalIzin++

				} else if status == "sakit" {
					mahasiswa[i].TotalSakit++

				} else if status == "alpa" {
					mahasiswa[i].TotalAlpa++
				}
			}
		}

		fmt.Println("✅ Kehadiran berhasil disimpan")

	} else {
		fmt.Println("❌ NIM tidak terdaftar pada data administrasi!")
	}
}

func tampilKehadiran(log arrayKehadiran, jumlahLog int) {
	var i int

	fmt.Println("====================================================")
	fmt.Println("LOG KEHADIRAN")
	fmt.Println("====================================================")

	for i = 0; i < jumlahLog; i++ {

		fmt.Println("Log Ke -", i+1)
		fmt.Println("NIM         :", log[i].NIM)
		fmt.Println("Kode Jadwal :", log[i].KodeJadwal)
		fmt.Println("Pertemuan   :", log[i].Pertemuan)
		fmt.Println("Status      :", log[i].Status)

		fmt.Println("----------------------------------------------------")
	}
}

func cariMaxAlpa(data arrayMahasiswa, jumlah int) int {
	var i, max int

	max = data[0].TotalAlpa

	for i = 1; i < jumlah; i++ {
		if data[i].TotalAlpa > max {
			max = data[i].TotalAlpa
		}
	}

	return max
}

func statistikKehadiran(data arrayMahasiswa, jumlah int) {
	var i, j int
	var totalKelas, hadirKelas, maxAlpa int
	var persen float64
	var sudahDiproses bool

	fmt.Println("====================================================")
	fmt.Println("STATISTIK KEHADIRAN PER KELAS")
	fmt.Println("====================================================")

	for i = 0; i < jumlah; i++ {

		sudahDiproses = false

		for j = 0; j < i; j++ {
			if data[j].Kelas == data[i].Kelas {
				sudahDiproses = true
			}
		}

		if !sudahDiproses {

			totalKelas = 0
			hadirKelas = 0

			for j = 0; j < jumlah; j++ {
				if data[j].Kelas == data[i].Kelas {

					totalKelas += data[j].TotalHadir + data[j].TotalIzin + data[j].TotalSakit + data[j].TotalAlpa
					hadirKelas += data[j].TotalHadir
				}
			}

			if totalKelas > 0 {
				persen = float64(hadirKelas) / float64(totalKelas) * 100
			} else {
				persen = 0
			}

			fmt.Println("Kelas                :", data[i].Kelas)
			fmt.Printf("Persentase Kehadiran : %.2f%%\n", persen)
			fmt.Println("----------------------------------------------------")
		}
	}

	if jumlah > 0 {

		maxAlpa = cariMaxAlpa(data, jumlah)
		
		fmt.Println("====================================================")
		fmt.Println("MAHASISWA DENGAN ALPA TERBANYAK")
		fmt.Println("====================================================")

		for i = 0; i < jumlah; i++ {
			if data[i].TotalAlpa == maxAlpa {

				fmt.Println("NIM        :", data[i].NIM)
				fmt.Println("Nama       :", data[i].Nama)
				fmt.Println("Kelas      :", data[i].Kelas)
				fmt.Println("Total Alpa :", data[i].TotalAlpa)
				fmt.Println("----------------------------------------------------")
			}
		}
	}
}