# 9RouterX — Router AI Gratis & Penghemat Token (Satu Binary)

**Gateway AI lokal berperforma tinggi dan router LLM yang kompatibel dengan OpenAI/Anthropic, dikompilasi menjadi satu binary Go.**

> Ini terjemahan Bahasa Indonesia dari [README utama](../../../README.md). Dokumen utama tetap berbahasa Inggris; halaman ini untuk kenyamanan pembaca Indonesia. Bila ada perbedaan, README Inggris adalah acuan.

## Ringkasan

9RouterX adalah alternatif **self-hosted** untuk 9Router dan LiteLLM — satu binary Go native yang Anda miliki sendiri: tata kelola keuangan per-kunci, semantic cache, dan 245 model gratis (24 tanpa kunci) yang berjalan lokal di port `20128`.

- Potong konsumsi token output tool sebesar **20–40%**.
- Otomatisasi failover bertingkat (**Langganan → Murah → Gratis**).
- Routing ke **394 penyedia AI** dan **245 model gratis** tanpa overhead runtime Node.js.

## Quick Start

Pasang 9RouterX, buat kunci API gateway lokal Anda di dashboard pada port `20128`, lalu jalankan completion pertama Anda dalam 3 langkah.

### 1. Pasang 9RouterX

> **Meningkatkan dari 9Router?** Data SQLite Anda yang sudah ada dibawa otomatis. Jalankan `9routerx service take-over` untuk menggantikan proses gateway lama beserta service autostart sistemnya dalam satu langkah.

**Opsi A — Lewat npm (Disarankan untuk Linux, macOS, dan Windows; butuh Node.js >= 18 hanya untuk pemasangan wrapper):**

```bash
npm install -g 9routerx
```

**Opsi B — Lewat Skrip Installer Resmi (Linux / macOS / Windows):**

```bash
# Linux & macOS
curl -fsSL https://raw.githubusercontent.com/yanstd888/9routerx/main/install.sh | bash
```

```powershell
# Windows (PowerShell)
irm https://raw.githubusercontent.com/yanstd888/9routerx/main/install.ps1 | iex
```

**Opsi C — Binary Standalone Siap Pakai:**

Unduh `9routerx-linux-amd64`, `9routerx-linux-arm64`, `9routerx-darwin-amd64`, `9routerx-darwin-arm64`, atau `9routerx-windows-amd64.exe` dari [GitHub Releases](https://github.com/yanstd888/9routerx/releases). Ini aset yang bisa dieksekusi, bukan arsip; verifikasi dengan `SHA256SUMS.txt`.

### 2. Jalankan & Buat Kunci API

```bash
9routerx
# Dashboard: http://localhost:20128 (Kata sandi bawaan: 123456 — ubah di Settings → Profile)
# Lanjut: Settings → API Keys → Create Key → salin kunci Anda (sk-...)
```

- **Login Bawaan:** Login pertama memakai kata sandi kompatibilitas `123456`. Segera ubah di **Settings → Profile**.
- **Catatan Auth Gateway:** `RequireApiKey` memvalidasi kunci klien terhadap database SQLite lokal Anda (`0 kunci terkonfigurasi = 401 Authentication required`). Selalu buat minimal satu kunci API gateway (`sk-...`) di **Settings → API Keys** sebelum mengirim request.

### 3. Kirim Request Pertama Anda (OpenCode Tanpa Kunci, Tanpa Login Upstream)

Setelah Anda membuat kunci gateway lokal (`sk-KUNCI-ANDA`), uji langsung dengan `oc/big-pickle` dari OpenCode Free tanpa login upstream apa pun.

```bash
curl http://127.0.0.1:20128/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer sk-KUNCI-ANDA" \
  -d '{
    "model": "oc/big-pickle",
    "messages": [
      {"role": "user", "content": "Verifikasi gateway lokal 9RouterX di port 20128 dalam satu kalimat."}
    ]
  }'
```

## Koneksi Penyedia (Providers)

Buka dashboard di `http://localhost:20128`, masuk ke **Providers**, lalu tambahkan koneksi untuk penyedia yang Anda pakai:

- **Kunci API (API key):** tempel kunci dari penyedia (OpenAI, DeepSeek, Groq, dan lainnya).
- **OAuth / langganan:** masuk lewat alur OAuth penyedia (Antigravity, Claude, dan lainnya) sekali saja.
- **Tanpa kunci (keyless):** sebagian model gratis bisa dipakai tanpa kunci sama sekali.

Setiap koneksi punya prioritas dan status aktif. 9RouterX memakai urutan itu untuk memilih akun saat sebuah model diminta.

## Combo (Failover Bertingkat)

**Combo** adalah rantai model yang dicoba berurutan saat model utama gagal atau kehabisan kuota. Strategi fallback bawaannya adalah **Langganan → Murah → Gratis**:

1. Coba model langganan Anda lebih dulu.
2. Bila kuota habis, turun ke model murah.
3. Bila tetap gagal, lanjut ke model gratis.

Buat combo di dashboard (**Combos → Create**), pilih model-modelnya, lalu arahkan klien Anda ke nama combo tersebut. Bila satu model gagal, 9RouterX otomatis mencoba kandidat berikutnya tanpa Anda perlu mengubah konfigurasi klien.

## Katalog Penyedia AI Gratis & Model Tanpa Kunci

9RouterX mendukung **394 penyedia AI** dan **245 model gratis** (24 di antaranya tanpa kunci). Model gratis bisa dipakai tanpa kunci API berbayar — berguna untuk mencoba gateway tanpa biaya.

Buka **Free Providers** di dashboard untuk melihat katalog lengkap, atau lihat bagian [Free AI Providers and Keyless Models Catalog](../../../README.md#free-ai-providers-and-keyless-models-catalog) di README Inggris.

## Variabel Lingkungan Opsional

Beberapa perilaku bisa diatur lewat variabel lingkungan (env). Semua **default-OFF** — tidak di-set berarti perilaku lama dipertahankan:

| Variabel | Efek |
| :--- | :--- |
| `9ROUTERX_MAX_REQUEST_BODY_BYTES` | Batas atas global body request JSON dalam byte (`10MB` bawaan). |
| `9ROUTERX_REQUEST_REDACTION` | Samar nilai sensitif (token bearer, kunci API) di log detail request. Tidak di-set = detail penuh disimpan (default). |
| `9ROUTERX_RESPONSE_COMPRESSION` | Kompres gzip respons non-streaming. Tidak di-set = tanpa kompresi (default). |
| `9ROUTERX_TOOL_CATALOG_SHRINK` | Kompres array `tools` pada request chat untuk memangkas token. Tidak di-set = katalog dikirim apa adanya (default). |

Lihat tabel lengkap di README Inggris.

## Dokumentasi Lanjutan

- Panduan instalasi & migrasi: [wiki — installation](https://yanstd888.github.io/9routerx/installation.html)
- README utama (Inggris): [README.md](../../../README.md)
- Kontribusi: [CONTRIBUTING.md](../../../CONTRIBUTING.md)

---

**9RouterX — semua port dan modifikasi kode sumber oleh [yanstd888](https://github.com/yanstd888/).**
