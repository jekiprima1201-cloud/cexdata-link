# CEX Data Ingestor (High-Performance Binary Engine)

Sistem pengumpul data pasar (*market data*) dari berbagai Centralized Exchanges (CEX) berkecepatan tinggi (skala milidetik) untuk kebutuhan analisis arbitrase. Sistem ini ditulis menggunakan bahasa **Go (Golang)** dengan sebagian besar logika di standard library, plus satu dependency eksternal untuk WebSocket (`github.com/gorilla/websocket`).

Sistem menggunakan penyimpanan **murni biner (`.bin`)** dengan pendekatan *Append-Only Storage* untuk meminimalkan beban I/O disk dan memastikan latensi penulisan yang sangat rendah.

---

## ⚡ Fitur Utama & Arsitektur

*   **Minimal External Dependency:** Hampir semua logika menggunakan *Standard Library* Go, dengan satu dependency eksternal untuk WebSocket (`github.com/gorilla/websocket`).
*   **Thread Isolation:** `Thread Agen (Jaringan)` fokus menerima aliran data pasar dari internet, sementara `Thread Engine (Penyimpanan)` fokus membekukan data dari memori ke disk secara berkala.
*   **Pre-Allocated RAM Buffer:** Memesan secara kaku **20.000 slot data** di RAM sejak awal aplikasi dinyalakan untuk menghindari proses alokasi memori dinamis yang memicu *Garbage Collection* (GC) delay.
*   **Zero-Allocation Memory:** Konversi data menjadi struktur biner 56-byte kini menggunakan manipulasi indeks memori secara langsung (*zero-allocation offset*), meningkatkan performa puluhan kali lipat tanpa beban GC.
*   **Robust WebSocket Connection:** Timeout baca WebSocket dikonfigurasi sebesar 30 detik untuk mengakomodasi koin dengan volume rendah tanpa memicu putusnya koneksi.
*   **High-Watermark Trigger (Batching):** Engine penyimpanan hanya akan bangun dan menulis ke disk jika data antrean di RAM sudah menyentuh **10.000 baris**. Sisa 10.000 slot digunakan sebagai *bumper* penyelamat data internet saat disk sedang menulis.
*   **Circuit Breaker (Tuas Berhenti Otomatis):** Jika terjadi *Data Tsunami* atau *Disk Bottleneck* yang menyebabkan RAM terisi penuh hingga **20.000 baris**, sistem akan memutus tuas otomatis secara instan (`SISTEM_AKTIF = false`), menghentikan penyerapan data, dan mencatat alasan kecelakaan ke file log.
*   **O(1) Fast Seek Indexing:** Setiap *batch* penulisan selesai, sistem mencatat koordinat byte ke file indeks terpisah (`.idx`), memungkinkan pembacaan data historis secara instan di masa depan menggunakan teknik byte-skipping.

---

## 📦 Skema Data Biner (56 Byte / Record)

Setiap satu baris data OHLCV dikompresi menjadi struktur biner kaku berukuran tepat **56 Byte** dengan urutan (*Big Endian*):

| Data Component | Go Type | Binary Type | Size | Description |
| :--- | :--- | :--- | :--- | :--- |
| **Timestamp** | `int64` | Int64 (Big Endian) | **8 Byte** | Unix Epoch Milidetik |
| **Symbol/Ticker**| `[8]byte`| Char[8] | **8 Byte** | Nama Aset (Padded space, misal: `BITGET  `) |
| **Open Price** | `float64`| Float64 (IEEE 754) | **8 Byte** | Harga Pembukaan |
| **High Price** | `float64`| Float64 (IEEE 754) | **8 Byte** | Harga Tertinggi |
| **Low Price** | `float64`| Float64 (IEEE 754) | **8 Byte** | Harga Terendah |
| **Close Price** | `float64`| Float64 (IEEE 754) | **8 Byte** | Harga Penutupan |
| **Volume** | `float64`| Float64 (IEEE 754) | **8 Byte** | Volume Transaksi |

---

## 🛠️ Cara Menjalankan

### Cara 1: Menjalankan dengan Docker (Rekomendasi - Paling Mudah)

Anda dapat menjalankan sistem ini tanpa repot menginstal Go. Cukup jalankan perintah Docker Compose berikut:

```bash
docker-compose up -d --build
```

Untuk melihat log dari aplikasi yang sedang berjalan:
```bash
docker-compose logs -f ingestor
```

Folder `storage_data` akan muncul otomatis di komputer Anda yang berisi *file-file* *binary* (`.bin`) dan *index* (`.idx`).

### Cara 2: Menjalankan Secara Manual (Memerlukan Golang)

1. Pastikan repository sudah berada dalam folder proyek dan `go.mod` telah ada.

	```bash
	go run ./cmd --api-url wss://stream.binance.com:9443/ws/btcusdt@miniTicker
	```

2. Atau gunakan environment variable `CEX_API_URL` untuk override URL tanpa mengubah command line.

	```bash
	# Linux / macOS
	export CEX_API_URL=wss://stream.binance.com:9443/ws/btcusdt@miniTicker
	go run ./cmd

	# Windows PowerShell
	$env:CEX_API_URL = "wss://stream.binance.com:9443/ws/btcusdt@miniTicker"
	go run ./cmd
	```
