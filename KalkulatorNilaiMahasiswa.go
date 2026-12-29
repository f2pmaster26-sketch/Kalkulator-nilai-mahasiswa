package main

import "fmt"

func main() {
	var tugas, uts, uas, nilaiAkhir, bobot, totalBobot, ip float64
	var jumlahMK, i int
	var indeks, jawab string
	var lulus bool

	jawab = "y"
	for jawab == "y" {
		fmt.Println("=========================================")
		fmt.Println("Program Kalkulator Nilai Mata Kuliah")
		fmt.Println("=========================================")
		fmt.Print("Jumlah mata kuliah: ")
		fmt.Scan(&jumlahMK)
		for jumlahMK < 1 {
			fmt.Println("Error: minimal 1 mata kuliah.")
			fmt.Print("Jumlah mata kuliah: ")
			fmt.Scan(&jumlahMK)
		}

		totalBobot = 0
		i = 1
		for i <= jumlahMK {
			fmt.Print("Nilai tugas (0-100): ")
			fmt.Scan(&tugas)
			for tugas < 0 || tugas > 100 {
				fmt.Println("Error: nilai tugas harus antara 0-100.")
				fmt.Print("Nilai tugas (0-100): ")
				fmt.Scan(&tugas)
			}

			fmt.Print("Nilai UTS (0-100): ")
			fmt.Scan(&uts)
			for uts < 0 || uts > 100 {
				fmt.Println("Error: nilai UTS harus antara 0-100.")
				fmt.Print("Nilai UTS (0-100): ")
				fmt.Scan(&uts)
			}

			fmt.Print("Nilai UAS (0-100): ")
			fmt.Scan(&uas)
			for uas < 0 || uas > 100 {
				fmt.Println("Error: nilai UAS harus antara 0-100.")
				fmt.Print("Nilai UAS (0-100): ")
				fmt.Scan(&uas)
			}

			nilaiAkhir = 0.3*tugas + 0.3*uts + 0.4*uas
			if nilaiAkhir >= 80 {
				indeks = "A"
				bobot = 4
			} else if nilaiAkhir >= 70 {
				indeks = "AB"
				bobot = 3.5
			} else if nilaiAkhir >= 65 {
				indeks = "B"
				bobot = 3
			} else if nilaiAkhir >= 60 {
				indeks = "BC"
				bobot = 2.5
			} else if nilaiAkhir >= 50 {
				indeks = "C"
				bobot = 2
			} else if nilaiAkhir >= 40 {
				indeks = "D"
				bobot = 1
			} else {
				indeks = "E"
				bobot = 0
			}

			lulus = nilaiAkhir >= 50
			fmt.Printf("Nilai akhir: %.2f | Indeks: %s\n", nilaiAkhir, indeks)
			if lulus {
				fmt.Println("Status: Lulus")
			} else {
				fmt.Println("Status: Tidak lulus")
			}

			totalBobot = totalBobot + bobot
			i = i + 1
		}

		ip = totalBobot / float64(jumlahMK)
		fmt.Printf("IP semester: %.2f\n", ip)
		fmt.Println("=========================================")

		fmt.Print("Hitung lagi? (y/n): ")
		fmt.Scan(&jawab)
	}
	fmt.Println("Selesai.")
}
