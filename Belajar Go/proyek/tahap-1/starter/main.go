package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ============================================================
//  SUDAH JADI — tidak perlu kamu ubah
//
//  Dua fungsi di bawah mengurus pembacaan ketikan user.
//  Isinya memakai bufio, strconv, dan strings — belum kamu
//  pelajari, dan tidak apa-apa. Yang perlu kamu tahu:
//
//    bacaBaris("Nama: ")   -> string
//    bacaAngka("Jumlah: ") -> (int, error)
//
//  bacaAngka mengembalikan DUA nilai. Errornya wajib diperiksa.
// ============================================================

var pembaca = bufio.NewScanner(os.Stdin)

func bacaBaris(pertanyaan string) string {
	fmt.Print(pertanyaan)
	pembaca.Scan()
	return strings.TrimSpace(pembaca.Text())
}

func bacaAngka(pertanyaan string) (int, error) {
	teks := bacaBaris(pertanyaan)

	angka, err := strconv.Atoi(teks)
	if err != nil {
		return 0, fmt.Errorf("%q bukan angka yang valid", teks)
	}

	return angka, nil
}

// ============================================================
//  BAGIAN YANG HARUS KAMU ISI
// ============================================================

// Milestone 1 -----------------------------------------------
//
// Ubah angka menjadi teks rupiah dengan pemisah ribuan.
//
//	formatRupiah(1350000) -> "Rp 1.350.000"
//	formatRupiah(75000)   -> "Rp 75.000"
//	formatRupiah(50)      -> "Rp 50"
//	formatRupiah(0)       -> "Rp 0"
//
// Petunjuk: jumlah % 1000 mengambil tiga digit terakhir,
//           jumlah / 1000 membuangnya. Ulangi dalam loop.
func formatRupiah(jumlah int) string {
	// TODO: ganti baris di bawah dengan versimu
	return fmt.Sprintf("Rp %d", jumlah)
}

// Milestone 2 -----------------------------------------------
//
// Kembalikan error kalau jumlah <= 0, selain itu nil.
// Pesan errornya harus menjelaskan apa yang salah.
func validasiJumlah(jumlah int) error {
	// TODO
	return nil
}

// Milestone 5 -----------------------------------------------
//
// Rata-rata per transaksi. Error kalau jumlahTransaksi == 0.
//
// HATI-HATI: kedua parameter int, hasilnya float64.
// Pembagian harus terjadi SETELAH konversi, bukan sebelum.
func rataRata(total int, jumlahTransaksi int) (float64, error) {
	// TODO
	return 0, nil
}

// Milestone 5 -----------------------------------------------
//
// Berapa persen `bagian` dari `keseluruhan`.
// Error kalau keseluruhan == 0.
func persentase(bagian int, keseluruhan int) (float64, error) {
	// TODO
	return 0, nil
}

// -----------------------------------------------------------

func tampilkanMenu(saldo int) {
	fmt.Println()
	fmt.Println("=== DOMPET ===")
	fmt.Println("Saldo:", formatRupiah(saldo))
	fmt.Println()
	fmt.Println("1. Catat Pemasukan")
	fmt.Println("2. Catat Pengeluaran")
	fmt.Println("3. Lihat Ringkasan")
	fmt.Println("4. Keluar")
}

func main() {
	// Kerangka hanya menyediakan saldo.
	// Milestone 3 menuntut kamu menambahkan variabel lain di sini.
	// Pikirkan: apa saja yang harus diingat program supaya bisa
	// membuat ringkasan nanti?
	saldo := 0

	fmt.Println("Selamat datang di Dompet!")

	for {
		tampilkanMenu(saldo)

		pilihan := bacaBaris("Pilih: ")

		switch pilihan {
		case "1":
			// TODO Milestone 3 — catat pemasukan
			fmt.Println("[belum dibuat] catat pemasukan")

		case "2":
			// TODO Milestone 4 — catat pengeluaran
			fmt.Println("[belum dibuat] catat pengeluaran")

		case "3":
			// TODO Milestone 6 — tampilkan ringkasan
			fmt.Println("[belum dibuat] ringkasan")

		case "4":
			fmt.Println("Terima kasih.")
			return

		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
