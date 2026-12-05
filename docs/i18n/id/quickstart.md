# Panduan Singkat 9RouterX (Bahasa Indonesia)

Panduan ini melengkapi [README Bahasa Indonesia](./README.md). Untuk dokumentasi lengkap, lihat README Inggris dan [wiki](https://yanstd888.github.io/9routerx/).

## Persyaratan

- **Binary:** tidak butuh Node.js saat berjalan (satu binary Go).
- **Build dari sumber:** Go 1.27 dan Bun 1.x (dashboard di-embed ke binary, jadi bangun web dulu), lalu `make build`.
- **Node.js >= 18:** hanya dibutuhkan untuk pemasangan wrapper npm.

## Port & Database

- Port bawaan: `20128`.
- Database SQLite: `DATA_DIR/db/data.sqlite`.
- Kompatibel drop-in dengan 9Router / 9router-go: data `providers`, koneksi OAuth, combo, kunci API klien, dan riwayat pemakaian terbawa tanpa migrasi.

| Mode | `DATA_DIR` bawaan |
| :--- | :--- |
| Linux / macOS | `~/.9router` |
| Windows | `%APPDATA%\9router` |
| Docker | mount `~/.9router:/data` dengan `-e DATA_DIR=/data` |

> **Peringatan:** jangan jalankan 9Router dan 9RouterX pada file SQLite yang sama secara bersamaan. Hentikan proses lama dulu agar hanya satu binary yang memegang kunci tulis SQLite.

## Langkah Pertama

1. Pasang: `npm install -g 9routerx` (atau unduh binary dari Releases).
2. Jalankan: `9routerx`.
3. Buka `http://localhost:20128`, login dengan `123456`, lalu ubah kata sandi.
4. Buat kunci API: **Settings → API Keys → Create Key**.
5. Tambah koneksi penyedia di **Providers**.
6. (Opsional) Buat **Combo** untuk failover bertingkat.

## Model Gratis untuk Uji Cepat

Tanpa kunci berbayar, Anda bisa langsung menguji dengan model gratis seperti `oc/big-pickle` (OpenCode Free). Beberapa model butuh login OAuth sekali (mis. `antigravity/gemini-3.7-flash-medium` lewat Google).

## Pemecahan Masalah

- **401 Authentication required:** belum ada kunci API gateway — buat satu di **Settings → API Keys**.
- **Gateway tidak merespons:** pastikan port `20128` tidak dipakai proses lain.
- **Kuota habis:** 9RouterX otomatis turun ke model murah/gratis bila Anda memakai combo.
