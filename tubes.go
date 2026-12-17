package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

const jumlahData = 10000
const ulangan = 5

var ukuranStandar = []int{1, 10, 20, 100, 1000, 10000}
var pembaca = bufio.NewReader(os.Stdin)
var riwayat []Pengujian

type Berita struct {
	ID        int
	Tanggal   string
	Timestamp int64
	Judul     string
}
type HasilUji struct {
	N        int
	Iteratif float64
	Rekursif float64
	Selisih  float64
	Valid    bool
}
type Pengujian struct {
	Skenario string
	Kriteria string
	Hasil    []HasilUji
}

func main() {
	data := buatData(jumlahData)
	for {
		fmt.Println("\n========== MENU PENGURUTAN BERITA ==========\n1. Tampilkan Data Berita\n2. Pengurutan Iteratif\n3. Pengurutan Rekursif\n4. Perbandingan Running Time\n5. Grafik Running Time\n6. Keluar\n============================================")
		pilihan := bacaBaris("Pilih menu: ")
		switch pilihan {
		case "1":
			tampilkan(data)
		case "2":
			menuUrut(data, false)
		case "3":
			menuUrut(data, true)
		case "4":
			menuPerbandingan(data)
		case "5":
			menuGrafik(data)
		case "6":
			fmt.Println("Program selesai.")
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}
func bacaBaris(teks string) string {
	fmt.Print(teks)
	s, err := pembaca.ReadString('\n')
	if err != nil && s == "" {
		os.Exit(0)
	}
	return strings.TrimSpace(s)
}
func buatData(jumlah int) []Berita {
	r := rand.New(rand.NewSource(10))
	data := make([]Berita, jumlah)
	topik := []string{"Ekonomi Digital", "Startup Teknologi", "Infrastruktur Transportasi",
		"Pendidikan Tinggi", "Kesehatan Masyarakat", "Energi Terbarukan", "Pariwisata Daerah",
		"Pertanian Modern", "Kecerdasan Buatan", "Perubahan Iklim", "Sepak Bola Nasional",
		"Layanan Publik"}
	aksi := []string{"Mendorong Pertumbuhan", "Diperbarui", "Meningkat Pesat", "Jadi Sorotan",
		"Dibahas Pemerintah", "Menarik Investor", "Hadapi Tantangan Baru", "Resmi Diluncurkan"}
	lokasi := []string{"di Surabaya", "di Jakarta", "di Jawa Timur", "di Indonesia",
		"di Bandung", "Secara Nasional"}
	awal := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < jumlah; i++ {
		tgl := awal.AddDate(0, 0, r.Intn(365))
		judul := topik[r.Intn(len(topik))] + " " + aksi[r.Intn(len(aksi))] + " " + lokasi[r.Intn(len(lokasi))]
		if r.Intn(3) == 0 {
			judul = judul + " dan " + topik[r.Intn(len(topik))]
		}
		data[i].ID = i + 1
		data[i].Tanggal = tgl.Format("2006-01-02")
		data[i].Judul = judul
		t, err := time.Parse("2006-01-02", data[i].Tanggal)
		if err == nil {
			data[i].Timestamp = t.Unix()
		}
	}
	return data
}
func tampilkan(data []Berita) {
	fmt.Println("\n========== DATA BERITA ==========")
	jumlah := len(data)
	if jumlah > 10 {
		jumlah = 10
	}
	for i := 0; i < jumlah; i++ {
		fmt.Printf("%2d. [%s] %s (ID: %d)\n", i+1, data[i].Tanggal, data[i].Judul, data[i].ID)
	}
	if len(data) > 10 {
		fmt.Printf("... dan %d data lainnya.\n", len(data)-10)
	}
	fmt.Printf("Total data: %d\n", len(data))
}
func infoKata(judul, kata string) (int, int) {
	j := strings.ToLower(judul)
	k := strings.ToLower(kata)
	return strings.Count(j, k), strings.Index(j, k)
}
func bandingKataKunci(a, b Berita, kata string) int {
	fa, pa := infoKata(a.Judul, kata)
	fb, pb := infoKata(b.Judul, kata)
	if fa != fb {
		if fa > fb {
			return -1
		}
		return 1
	}
	if pa != pb {
		if pa < pb {
			return -1
		}
		return 1
	}
	if a.Timestamp > b.Timestamp {
		return -1
	}
	if a.Timestamp < b.Timestamp {
		return 1
	}
	return 0
}
func bandingkan(a, b Berita, mode, kata string, balik bool) int {
	c := 0
	if mode == "katakunci" {
		c = bandingKataKunci(a, b, kata)
	} else {
		if a.Timestamp > b.Timestamp {
			c = -1
		} else if a.Timestamp < b.Timestamp {
			c = 1
		}
	}
	if balik {
		c = -c
	}
	return c
}
func sebelum(a, b Berita, mode, kata string, balik bool) bool {
	return bandingkan(a, b, mode, kata, balik) <= 0
}
func merge(data []Berita, kiri, tengah, kanan int, mode, kata string, balik bool) {
	temp := make([]Berita, kanan-kiri)
	i := kiri
	j := tengah
	k := 0
	for i < tengah && j < kanan {
		if sebelum(data[i], data[j], mode, kata, balik) {
			temp[k] = data[i]
			i++
		} else {
			temp[k] = data[j]
			j++
		}
		k++
	}
	for i < tengah {
		temp[k] = data[i]
		i++
		k++
	}
	for j < kanan {
		temp[k] = data[j]
		j++
		k++
	}
	for idx := 0; idx < len(temp); idx++ {
		data[kiri+idx] = temp[idx]
	}
}
func mergeIteratif(data []Berita, mode, kata string, balik bool) []Berita {
	n := len(data)
	res := make([]Berita, n)
	copy(res, data)
	if n <= 1 {
		return res
	}
	for lebar := 1; lebar < n; lebar *= 2 {
		for kiri := 0; kiri < n; kiri += 2 * lebar {
			tengah := kiri + lebar
			kanan := kiri + 2*lebar
			if tengah > n {
				tengah = n
			}
			if kanan > n {
				kanan = n
			}
			merge(res, kiri, tengah, kanan, mode, kata, balik)
		}
	}
	return res
}
func mergeRekursif(data []Berita, mode, kata string, balik bool) []Berita {
	n := len(data)
	if n <= 1 {
		res := make([]Berita, n)
		copy(res, data)
		return res
	}
	tengah := n / 2
	kiriUrut := mergeRekursif(data[:tengah], mode, kata, balik)
	kananUrut := mergeRekursif(data[tengah:], mode, kata, balik)
	res := make([]Berita, 0, n)
	res = append(res, kiriUrut...)
	res = append(res, kananUrut...)
	merge(res, 0, tengah, n, mode, kata, balik)
	return res
}
func deskripsi(mode, kata string, balik bool) string {
	if mode == "katakunci" {
		arah := "paling relevan dulu"
		if balik {
			arah = "paling tidak relevan dulu"
		}
		return fmt.Sprintf("Kata kunci \"%s\" (%s)", kata, arah)
	}
	if balik {
		return "Tanggal publikasi (terlama ke terbaru)"
	}
	return "Tanggal publikasi (terbaru ke terlama)"
}
func pilihKriteria() (string, string, bool, bool) {
	mode := ""
	kata := ""
	balik := false
	fmt.Println("\nUrutkan berdasarkan:")
	fmt.Println("1. Tanggal Publikasi")
	fmt.Println("2. Kata Kunci Pencarian (pada judul)")
	pilihan := bacaBaris("Pilih: ")
	if pilihan == "1" {
		mode = "tanggal"
	} else if pilihan == "2" {
		mode = "katakunci"
		kata = bacaBaris("Masukkan kata kunci: ")
		if kata == "" {
			fmt.Println("Kata kunci tidak boleh kosong!")
			return "", "", false, false
		}
	} else {
		fmt.Println("Pilihan pengurutan tidak valid!")
		return "", "", false, false
	}
	fmt.Println("\nArah pengurutan:")
	if mode == "tanggal" {
		fmt.Println("1. Terbaru ke terlama")
		fmt.Println("2. Terlama ke terbaru")
	} else {
		fmt.Println("1. Paling relevan dulu")
		fmt.Println("2. Paling tidak relevan dulu")
	}
	arah := bacaBaris("Pilih: ")
	if arah == "2" {
		balik = true
	} else if arah != "1" {
		fmt.Println("Arah pengurutan tidak valid!")
		return "", "", false, false
	}
	return mode, kata, balik, true
}
func lamaMs(mulai time.Time) float64 {
	return float64(time.Since(mulai).Nanoseconds()) / 1e6
}
func menuUrut(data []Berita, rekursif bool) {
	nama := "ITERATIF"
	if rekursif {
		nama = "REKURSIF"
	}
	n, err := strconv.Atoi(bacaBaris(fmt.Sprintf("\nMasukkan jumlah data yang ingin diurutkan (1-%d): ", len(data))))
	if err != nil || n < 1 || n > len(data) {
		fmt.Println("Jumlah data tidak valid!")
		return
	}
	mode, kata, balik, ok := pilihKriteria()
	if !ok {
		return
	}
	input := make([]Berita, n)
	copy(input, data[:n])
	var hasil []Berita
	mulai := time.Now()
	if rekursif {
		hasil = mergeRekursif(input, mode, kata, balik)
	} else {
		hasil = mergeIteratif(input, mode, kata, balik)
	}
	durasi := lamaMs(mulai)
	fmt.Printf("\n --- HASIL PENGURUTAN %s ---\n", nama)
	fmt.Println("Kriteria:", deskripsi(mode, kata, balik))
	tampilkan(hasil)
	fmt.Printf("Running Time: %.6f ms\n", durasi)
}
func namaSkenario(s string) string {
	if s == "best" {
		return "Best Case (sudah terurut)"
	}
	if s == "worst" {
		return "Worst Case (terurut terbalik)"
	}
	return "Average Case (acak)"
}
func pilihSkenario() string {
	fmt.Println("\nKondisi awal data:")
	fmt.Println("1. Best Case    (sudah terurut)")
	fmt.Println("2. Average Case (acak)")
	fmt.Println("3. Worst Case   (terurut terbalik)")
	pilihan := bacaBaris("Pilih: ")
	if pilihan == "1" {
		return "best"
	} else if pilihan == "2" {
		return "average"
	} else if pilihan == "3" {
		return "worst"
	}
	return ""
}
func bangunSkenario(data []Berita, n int, skenario, mode, kata string, balik bool) []Berita {
	sub := make([]Berita, n)
	copy(sub, data[:n])
	if skenario == "average" {
		return sub
	}
	sort.SliceStable(sub, func(i, j int) bool {
		return bandingkan(sub[i], sub[j], mode, kata, balik) < 0
	})
	if skenario == "worst" {
		for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
			sub[i], sub[j] = sub[j], sub[i]
		}
	}
	return sub
}
func ukurRataRata(rekursif bool, input []Berita, mode, kata string, balik bool) float64 {
	batch := 1
	if len(input) < 1000 {
		batch = 1000 / len(input)
	}
	jalankan := func() {
		if rekursif {
			mergeRekursif(input, mode, kata, balik)
		} else {
			mergeIteratif(input, mode, kata, balik)
		}
	}
	jalankan()
	total := 0.0
	for r := 0; r < ulangan; r++ {
		runtime.GC()
		mulai := time.Now()
		for b := 0; b < batch; b++ {
			jalankan()
		}
		total += lamaMs(mulai) / float64(batch)
	}
	return total / float64(ulangan)
}
func sama(a, b []Berita) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i].ID != b[i].ID {
			return false
		}
	}
	return true
}
func sudahTerurut(h []Berita, mode, kata string, balik bool) bool {
	for i := 0; i < len(h)-1; i++ {
		if bandingkan(h[i], h[i+1], mode, kata, balik) > 0 {
			return false
		}
	}
	return true
}
func ujiUkuran(data []Berita, n int, skenario, mode, kata string, balik bool) HasilUji {
	input := bangunSkenario(data, n, skenario, mode, kata, balik)
	var h HasilUji
	h.N = n
	h.Iteratif = ukurRataRata(false, input, mode, kata, balik)
	h.Rekursif = ukurRataRata(true, input, mode, kata, balik)
	h.Selisih = h.Rekursif - h.Iteratif
	a := mergeIteratif(input, mode, kata, balik)
	b := mergeRekursif(input, mode, kata, balik)
	h.Valid = sama(a, b) && sudahTerurut(a, mode, kata, balik)
	return h
}
func jalankanPengujian(data []Berita, ukuran []int, skenario, mode, kata string, balik bool) Pengujian {
	var p Pengujian
	p.Skenario = skenario
	p.Kriteria = deskripsi(mode, kata, balik)
	fmt.Printf("\nMenguji %s - %s ...\n", namaSkenario(skenario), p.Kriteria)
	for _, n := range ukuran {
		fmt.Printf("  n = %d ...\n", n)
		p.Hasil = append(p.Hasil, ujiUkuran(data, n, skenario, mode, kata, balik))
	}
	riwayat = append(riwayat, p)
	return p
}
func cetakTabel(p Pengujian) {
	fmt.Printf("\nSkenario : %s\n", namaSkenario(p.Skenario))
	fmt.Printf("Kriteria : %s\n", p.Kriteria)
	fmt.Printf("Rata-rata dari %d kali pengulangan (satuan: ms)\n", ulangan)
	baris := "+----+--------+----------------+----------------+----------------+-----------+----------+"
	fmt.Println(baris)
	fmt.Printf("| %-2s | %6s | %14s | %14s | %14s | %-9s | %-8s |\n",
		"No", "n", "Iteratif (ms)", "Rekursif (ms)", "Selisih (ms)", "Tercepat", "Validasi")
	fmt.Println(baris)
	for i, h := range p.Hasil {
		cepat := "Iteratif"
		if h.Rekursif < h.Iteratif {
			cepat = "Rekursif"
		}
		status := "SAMA"
		if !h.Valid {
			status = "BEDA"
		}
		fmt.Printf("| %2d | %6d | %14.6f | %14.6f | %14.6f | %-9s | %-8s |\n",
			i+1, h.N, h.Iteratif, h.Rekursif, h.Selisih, cepat, status)
	}
	fmt.Println(baris)
	fmt.Println("Selisih = Rekursif - Iteratif (positif: iteratif lebih cepat)")
}
func menuPerbandingan(data []Berita) {
	fmt.Println("\n--- PERBANDINGAN RUNNING TIME ---")
	fmt.Println("1. Uji ukuran input standar (n = 1, 10, 20, 100, 1000, 10000)")
	fmt.Println("2. Uji ukuran input yang ditentukan sendiri")
	fmt.Println("3. Uji lengkap: ukuran standar pada 3 kondisi data (Best, Average, Worst)")
	pilihan := bacaBaris("Pilih: ")
	if pilihan != "1" && pilihan != "2" && pilihan != "3" {
		fmt.Println("Pilihan tidak valid!")
		return
	}
	ukuran := ukuranStandar
	if pilihan == "2" {
		ukuran = nil
		teks := bacaBaris(fmt.Sprintf("Masukkan n (1-%d), pisahkan dengan koma bila lebih dari satu: ", len(data)))
		for _, s := range strings.Split(teks, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || n < 1 || n > len(data) {
				fmt.Println("Ukuran input tidak valid!")
				return
			}
			ukuran = append(ukuran, n)
		}
		sort.Ints(ukuran)
	}
	mode, kata, balik, ok := pilihKriteria()
	if !ok {
		return
	}
	if pilihan == "3" {
		semua := []string{"best", "average", "worst"}
		for _, s := range semua {
			p := jalankanPengujian(data, ukuran, s, mode, kata, balik)
			cetakTabel(p)
		}
		return
	}
	skenario := pilihSkenario()
	if skenario == "" {
		fmt.Println("Pilihan kondisi data tidak valid!")
		return
	}
	p := jalankanPengujian(data, ukuran, skenario, mode, kata, balik)
	cetakTabel(p)
}
func menuGrafik(data []Berita) {
	fmt.Println("\n--- GRAFIK RUNNING TIME ---")
	var p Pengujian
	ada := false
	for i := len(riwayat) - 1; i >= 0; i-- {
		if len(riwayat[i].Hasil) >= 2 {
			p = riwayat[i]
			ada = true
			break
		}
	}
	if ada {
		fmt.Printf("Hasil pengujian terakhir: %s | %s\n", namaSkenario(p.Skenario), p.Kriteria)
		fmt.Println("1. Gunakan hasil pengujian terakhir")
		fmt.Println("2. Lakukan pengujian baru (n standar)")
		pilihan := bacaBaris("Pilih: ")
		if pilihan == "2" {
			ada = false
		} else if pilihan != "1" {
			fmt.Println("Pilihan tidak valid!")
			return
		}
	}
	if !ada {
		mode, kata, balik, ok := pilihKriteria()
		if !ok {
			return
		}
		skenario := pilihSkenario()
		if skenario == "" {
			fmt.Println("Pilihan kondisi data tidak valid!")
			return
		}
		p = jalankanPengujian(data, ukuranStandar, skenario, mode, kata, balik)
	}
	cetakTabel(p)
	nama := "grafik_running_time_" + p.Skenario + ".svg"
	err := tulisSVG(p, nama)
	if err != nil {
		fmt.Println("Gagal menyimpan grafik SVG:", err)
		return
	}
	fmt.Printf("\nGrafik SVG tersimpan pada berkas: %s\n", nama)
}
func tulisSVG(p Pengujian, nama string) error {
	const w, h = 900.0, 560.0
	left, top, pw, ph := 90.0, 90.0, 770.0, 370.0
	log := func(v float64) float64 { return math.Log10(math.Max(v, 0.000001)) }
	minX, maxX := float64(p.Hasil[0].N), float64(p.Hasil[len(p.Hasil)-1].N)
	minY, maxY := math.Inf(1), math.Inf(-1)
	for _, v := range p.Hasil {
		minY = math.Min(minY, math.Min(v.Iteratif, v.Rekursif))
		maxY = math.Max(maxY, math.Max(v.Iteratif, v.Rekursif))
	}
	x0, x1, y0, y1 := log(minX), log(maxX), math.Floor(log(minY)), math.Ceil(log(maxY))
	if x1 == x0 {
		x1++
	}
	if y1 == y0 {
		y1++
	}
	px := func(v float64) float64 { return left + (log(v)-x0)/(x1-x0)*pw }
	py := func(v float64) float64 { return top + ph - (log(v)-y0)/(y1-y0)*ph }
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`, w, h, w, h)
	fmt.Fprintf(&b, `<rect width="100%%" height="100%%" fill="white"/><text x="450" y="30" text-anchor="middle" font-size="18">Perbandingan Running Time Merge Sort</text>`)
	fmt.Fprintf(&b, `<text x="450" y="55" text-anchor="middle" font-size="13">%s | %s</text>`, namaSkenario(p.Skenario), p.Kriteria)
	for d := y0; d <= y1; d++ {
		y := py(math.Pow(10, d))
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="860" y2="%.1f" stroke="#ddd"/><text x="80" y="%.1f" text-anchor="end" font-size="11">10^%.0f</text>`, y, y, y+4, y+4, d)
	}
	for _, v := range p.Hasil {
		x := px(float64(v.N))
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="#eee"/><text x="%.1f" y="480" text-anchor="middle" font-size="11">%d</text>`, x, top, x, top+ph, x, v.N)
	}
	fmt.Fprintf(&b, `<line x1="90" y1="90" x2="90" y2="460" stroke="black"/><line x1="90" y1="460" x2="860" y2="460" stroke="black"/><text x="475" y="525" text-anchor="middle">Ukuran input (n)</text><text transform="translate(25 275) rotate(-90)" text-anchor="middle">Running time (ms)</text>`)
	for k, warna := range []string{"#1f77b4", "#d62728"} {
		var points []string
		for _, v := range p.Hasil {
			y := v.Iteratif
			if k == 1 {
				y = v.Rekursif
			}
			points = append(points, fmt.Sprintf("%.1f,%.1f", px(float64(v.N)), py(y)))
		}
		fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="2.5"/>`, strings.Join(points, " "), warna)
		for _, v := range p.Hasil {
			y := v.Iteratif
			if k == 1 {
				y = v.Rekursif
			}
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`, px(float64(v.N)), py(y), warna)
		}
	}
	b.WriteString(`<text x="110" y="110" fill="#1f77b4">Merge Sort Iteratif</text><text x="110" y="130" fill="#d62728">Merge Sort Rekursif</text></svg>`)
	return os.WriteFile(nama, []byte(b.String()), 0644)
}
