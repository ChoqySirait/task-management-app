# Task Management App

Aplikasi manajemen task sederhana yang terdiri dari frontend Next.js, backend Golang (Gin), dan database PostgreSQL.

## Fitur

- Autentikasi login menggunakan JWT (HS256)
- Melihat daftar user untuk pilihan assignee
- CRUD task (lihat, tambah, edit, ubah status, dan hapus dengan konfirmasi)
- Pengurutan daftar task berdasarkan deadline terdekat
- Dokumentasi API dalam format Postman Collection v2.1
- Bonus: chatbot berbasis Gemini dengan function calling untuk menjawab pertanyaan seputar data task

## Stack Teknologi

- **Frontend:** Next.js (App Router), TypeScript, Tailwind CSS
- **Backend:** Golang, Gin, GORM, `golang-jwt/jwt/v5`, `bcrypt`, `gin-contrib/cors`, `godotenv`
- **Database:** PostgreSQL 17 (Docker Compose)
- **Chatbot (Bonus):** Gemini API melalui `google.golang.org/genai`

## ERD

![Entity Relationship Diagram](erd.png)

## Cara Menjalankan

### Prasyarat

- Go 1.27.3 ke atas
- Node.js dan npm
- PostgreSQL, lewat Docker atau yang sudah terpasang di komputer

### 1. Siapkan PostgreSQL

Pilih salah satu.

**Opsi A: dengan Docker.** Dari folder utama proyek:

```bash
docker compose up -d
```

Database `task_management` dibuat otomatis, dan `DATABASE_URL` di `.env.example` sudah sesuai.

**Opsi B: tanpa Docker.** Gunakan PostgreSQL yang sudah terpasang, lalu buat database lewat pgAdmin atau perintah berikut:

```bash
psql -U postgres -c "CREATE DATABASE task_management;"
```

Setelah membuat `backend/.env` pada langkah 2, sesuaikan user, password, dan port pada `DATABASE_URL`:

```
DATABASE_URL=postgres://USER:PASSWORD@localhost:5432/task_management?sslmode=disable
```

Opsi B juga bisa dipakai jika port `5432` sudah digunakan oleh PostgreSQL lain.

### 2. Siapkan File Environment

**Windows (PowerShell):**

```powershell
Copy-Item backend\.env.example backend\.env
Copy-Item frontend\.env.example frontend\.env.local
```

**macOS / Linux:**

```bash
cp backend/.env.example backend/.env
cp frontend/.env.example frontend/.env.local
```

Buka `backend/.env` lalu ganti `JWT_SECRET` dengan teks acak yang aman. `GEMINI_API_KEY` boleh dikosongkan jika belum ingin mencoba fitur chatbot.

### 3. Isi Data Awal

Masuk ke folder `backend` lalu jalankan:

```bash
cd backend
go run ./cmd/seed
```

Perintah ini membuat tabel `users` dan `tasks` lewat AutoMigrate serta mengisi 3 user demo dan 5 contoh task. Aman dijalankan berulang kali tanpa membuat data ganda.

### 4. Jalankan Backend

Dari folder `backend`:

```bash
go run .
```

Backend berjalan di `http://localhost:8080`.

### 5. Jalankan Frontend

Buka terminal baru, masuk ke folder `frontend`, pasang dependensi (jika belum), lalu jalankan server pengembangan:

```bash
cd frontend
npm install
npm run dev
```

Frontend berjalan di `http://localhost:3000`.

## Akun Demo

Semua akun demo menggunakan password: `password123`

| Nama | Email |
|---|---|
| Choqy Sirait | `choqy@example.com` |
| Andi Pratama | `andi@example.com` |
| Siti Rahma | `siti@example.com` |

## Daftar Endpoint

Endpoint selain `/health` dan `/auth/login` wajib menyertakan header `Authorization: Bearer <token>`.

| Method | Endpoint | Keterangan |
|---|---|---|
| `GET` | `/health` | Mengecek status server dan koneksi database |
| `POST` | `/auth/login` | Login dan mendapatkan JWT `access_token` |
| `GET` | `/users` | Mengambil daftar user (`id`, `name`, `email`) |
| `GET` | `/tasks` | Mengambil semua task urut dari deadline terdekat |
| `GET` | `/tasks/:id` | Mengambil detail satu task |
| `POST` | `/tasks` | Menambahkan task baru (`201`) |
| `PUT` | `/tasks/:id` | Mengubah seluruh isi task |
| `PATCH` | `/tasks/:id/status` | Mengubah status task saja (`todo`, `in_progress`, `done`) |
| `DELETE` | `/tasks/:id` | Menghapus task (`204`) |
| `POST` | `/chat` | Mengirim pertanyaan seputar data task ke chatbot |

## Cara Mengimpor Postman Collection

1. Buka aplikasi Postman.
2. Klik **Import** lalu pilih file `docs/postman_collection.json`.
3. Pastikan variabel koleksi `base_url` bernilai `http://localhost:8080`.
4. Jalankan request **Auth > Login** terlebih dahulu. Script di request login akan otomatis menyimpan `access_token` ke variabel koleksi `token`.
5. Jalankan endpoint di folder **Users**, **Tasks**, dan **Chat** yang sudah otomatis memakai Bearer `{{token}}`.

## Chatbot (Bonus)

- **Cara kerja:** Endpoint `POST /chat` mengirim pertanyaan pengguna ke Gemini dengan mode function calling. LLM tidak menulis SQL dan tidak mengakses database langsung, melainkan hanya dapat memanggil dua fungsi baca data: `get_tasks` (filter opsional: daftar status, tanggal deadline, potongan judul) dan `count_tasks` (filter opsional: daftar status). Jawaban disusun berdasarkan hasil kedua fungsi tersebut. Perhitungan "hari ini" memakai zona waktu `Asia/Jakarta` dengan `time/tzdata`.
- **Library dan model:** Menggunakan SDK resmi Go `google.golang.org/genai` dengan model bawaan `gemini-3.8-flash` (dapat diubah melalui `GEMINI_MODEL` di `backend/.env`).
- **Cara menjalankan:** Isi `GEMINI_API_KEY` di `backend/.env` menggunakan API key dari Google AI Studio, lalu jalankan ulang backend. Panel chat tersedia di halaman `/tasks`. Jika API key kosong atau layanan sedang gangguan, endpoint mengembalikan status `503` dan fitur CRUD lain tetap berjalan normal.

## Penggunaan AI

Pengerjaan proyek ini dibantu oleh asisten AI pada bagian berikut:
- Pembuatan ERD (`erd.png`)
- Pembuatan struktur dan kode backend Golang (konfigurasi, model GORM, seed, middleware JWT, handler auth/user/task, dan routing)
- Pembuatan koleksi Postman `docs/postman_collection.json`
- Pembuatan halaman dan komponen frontend Next.js (`/login`, `/tasks`, `TaskForm`, `ChatPanel`, dan helper `lib/api.ts`)
- Implementasi integrasi chatbot Gemini dengan function calling (`backend/chatbot/` dan `backend/handlers/chat.go`)
- Penyusunan draf dokumentasi `README.md`
