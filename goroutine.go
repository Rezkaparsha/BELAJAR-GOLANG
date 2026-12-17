package main

import (
	"fmt"
	"time"
)

// 1. GOROUTINE

// sendMail digunakan untuk simulasi mengirim email.
// Fungsi ini membutuhkan waktu 1 detik untuk menyelesaikan proses.
//
// time.Sleep() hanya digunakan sebagai simulasi
// proses yang membutuhkan waktu.
//
// func sendMail(target string) {
// 	time.Sleep(1 * time.Second)
//
// 	fmt.Println("Email sukses dikirim ke:", target)
// }

// 2. CHANNEL

// fetchDataAPI digunakan untuk simulasi mengambil data dari API.
//
// Parameter:
// ch chan string = channel untuk mengirim data bertipe string.
func fetchDataAPI(ch chan string) {

	fmt.Println("Sedang mengambil data dari API...")

	// Simulasi proses mengambil data selama 2 detik.
	time.Sleep(2 * time.Second)

	// Mengirim hasil pengambilan data ke channel.
	// Operator <- digunakan untuk mengirim data.
	ch <- "Data user berhasil diambil"

	// Baris ini dijalankan setelah pengiriman
	// melalui channel berhasil.
	fmt.Println("Data terkirim ke channel")
}

func main() {

	// 3. SYNCHRONOUS (BLOCKING)
	// Synchronous berarti proses dijalankan
	// secara berurutan.
	//
	// Proses berikutnya baru dijalankan
	// setelah proses sebelumnya selesai.
	//
	// sendMail("rezka@gmail.com")
	// sendMail("budi@gmail.com")
	// sendMail("beni@gmail.com")
	// sendMail("maul@gmail.com")
	// sendMail("edo@gmail.com")

	// 4. ASYNCHRONOUS DENGAN GOROUTINE
	// Keyword go digunakan untuk menjalankan
	// fungsi dalam Goroutine baru.
	//
	// Setiap pemanggilan sendMail() bisa berjalan
	// secara concurrent (bersamaan dalam proses).
	//
	// go sendMail("rezka@gmail.com")
	// go sendMail("budi@gmail.com")
	// go sendMail("beni@gmail.com")
	// go sendMail("maul@gmail.com")

	// fmt.Println("Semua proses selesai")

	// CATATAN:
	// Jika main() selesai lebih dahulu,
	// Goroutine lain bisa berhenti sebelum
	// menyelesaikan pekerjaannya.
	//
	// time.Sleep(2 * time.Second)
	//
	// Sleep bisa dipakai untuk percobaan sederhana,
	// tetapi bukan cara yang tepat untuk memastikan
	// semua Goroutine selesai.
	
	// 5. IMPLEMENTASI CHANNEL	
	fmt.Println("-- CHANNEL --")
	// Membuat channel bernama promise.
	//
	// make(chan string) berarti membuat
	// channel yang membawa data string.
	promise := make(chan string)

	// Menjalankan fetchDataAPI sebagai Goroutine.
	//
	// Proses mengambil data berlangsung
	// dalam Goroutine terpisah.
	go fetchDataAPI(promise)

	// Baris ini dapat langsung dijalankan
	// tanpa menunggu fetchDataAPI selesai.
	fmt.Println("Loading... Tunggu data API")

	// Menerima data dari channel.
	//
	// Jika belum ada data, proses main akan
	// menunggu sampai data tersedia.
	dataDariAPI := <-promise

	// Menampilkan data yang diterima.
	fmt.Println("Hasil:", dataDariAPI)

	// 6. KAPAN MENGGUNAKAN GOROUTINE?
	// Gunakan Goroutine ketika:
	//
	// 1. Menjalankan beberapa tugas independen.
	// 2. Mengambil data dari beberapa API.
	// 3. Memproses beberapa file.
	// 4. Mengirim notifikasi.
	// 5. Menjalankan pekerjaan yang dapat
	//    dilakukan secara concurrent.

	// Hindari Goroutine ketika:
	//
	// 1. Proses sangat sederhana dan berurutan.
	// 2. Tugas berikutnya bergantung langsung
	//    pada hasil tugas sebelumnya.
	// 3. Tidak ada manfaat dari concurrency.
	// 4. Belum tersedia cara mengatur sinkronisasi
	//    dan akses data bersama dengan aman.
}