# Yeon Photo Gallery

Aplikasi Photo Gallery yang terdiri dari Go Backend, Next.js Web Frontend, React Native Mobile App, dan PostgreSQL Database. Seluruh service dapat dijalankan menggunakan Docker Compose.

## 1. Tech Stack

| Komponen | Teknologi |
|---|---|
| Backend | Go, Gin, GORM |
| Database | PostgreSQL 18 |
| Web Frontend | Next.js, React |
| Mobile | React Native, Expo |
| Containerization | Docker, Docker Compose |
| Image Storage | ImageKit |
| Authentication | JWT |

## 2. Project Structure

```text
Yeon/
├── backend/
│   ├── Dockerfile
│   ├── .env
│   └── ...
│
├── frontend/
│   ├── Dockerfile
│   ├── .env.local
│   └── ...
│
├── mobile/
│   ├── Dockerfile
│   ├── .dockerignore
│   ├── .env
│   └── ...
│
├── database/
│   └── (Database backup dan file restore)
│
├── compose.yaml
├── .env
└── README.md
```

## 3. Requirements

Pastikan komputer sudah memiliki:

- Docker Desktop
- Docker Compose (tersedia melalui Docker Desktop)
- Git
- Expo Go pada smartphone untuk menjalankan aplikasi mobile

Tidak perlu menginstal PostgreSQL, Go, atau Node.js secara manual untuk menjalankan service yang sudah dikontainerisasi.

## 4. Environment Configuration

Sebelum menjalankan aplikasi, siapkan file environment.

### Root `.env`

Buat file `.env` di folder utama project:

```env
POSTGRES_PASSWORD=your_secure_database_password
```

### Backend `.env`

Buat file `backend/.env`:

```env
DB_HOST=yeon-db
DB_USER=postgres
DB_PASSWORD=your_secure_database_password
DB_NAME=photo_gallery
DB_PORT=5432

JWT_SECRET=your_long_random_jwt_secret

IMAGEKIT_PUBLIC_KEY=your_imagekit_public_key
IMAGEKIT_PRIVATE_KEY=your_imagekit_private_key
IMAGEKIT_URL_ENDPOINT=your_imagekit_url_endpoint
```

Pastikan `DB_PASSWORD` sama dengan `POSTGRES_PASSWORD` di root `.env`.

**Penting:** Di dalam Docker Compose, backend menggunakan hostname `yeon-db` untuk mengakses database, bukan `localhost`.

### Frontend Environment

Frontend menggunakan build argument:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

Nilai tersebut sudah dikonfigurasi pada `compose.yaml`.

### Mobile Environment

Buat atau sesuaikan `mobile/.env`:

```env
EXPO_PUBLIC_API_URL=http://YOUR_COMPUTER_IP:8080/api
```

Ganti `YOUR_COMPUTER_IP` dengan alamat IP lokal komputer yang menjalankan Docker.

Contoh:

```env
EXPO_PUBLIC_API_URL=http://192.168.1.10:8080/api
```

Jangan menggunakan `localhost` untuk alamat API dari smartphone fisik karena `localhost` akan mengarah ke smartphone itu sendiri.

## 5. Running Application with Docker

Pastikan terminal berada di folder utama project Yeon.

### Build dan jalankan seluruh service

```powershell
docker compose up -d --build
```

Perintah tersebut akan:

1. Membuat atau membangun Docker image.
2. Membuat container yang diperlukan.
3. Menjalankan PostgreSQL.
4. Menjalankan Go Backend.
5. Menjalankan Next.js Frontend.
6. Menjalankan Expo Mobile.

### Memeriksa status container

```powershell
docker compose ps
```

Pastikan seluruh container berjalan.

### Melihat log seluruh service

```powershell
docker compose logs -f
```

Untuk melihat log service tertentu:

```powershell
docker compose logs -f yeon-db
docker compose logs -f yeon-api
docker compose logs -f yeon-frontend
docker compose logs -f yeon-mobile
```

Tekan `Ctrl + C` untuk keluar dari tampilan log. Container tetap berjalan.

## 6. Application Access

Setelah semua service berjalan, aplikasi dapat diakses melalui:

| Service | Address |
|---|---|
| Web Frontend | http://localhost:3000 |
| Go Backend | http://localhost:8080 |
| PostgreSQL | localhost:5433 |
| Expo Metro | Port 8081 |

### Mobile Application

Untuk membuka aplikasi mobile:

1. Jalankan Docker Compose.
2. Jalankan `docker compose logs -f yeon-mobile`.
3. Tunggu proses Metro Bundler selesai.
4. Scan QR code menggunakan aplikasi Expo Go.
5. Tunggu aplikasi terbuka di smartphone.

Expo menggunakan tunnel ngrok sesuai konfigurasi mobile.

## 7. Docker Services

| Service | Container Name | Port |
|---|---|---|
| PostgreSQL | yeon-db | 5433:5432 |
| Go Backend | yeon-api | 8080:8080 |
| Next.js Frontend | yeon-frontend | 3000:3000 |
| Expo Mobile | yeon-mobile | 8081:8081 |

### Service Dependencies

- `yeon-api` menunggu PostgreSQL berstatus healthy.
- `yeon-frontend` bergantung pada service backend.
- `yeon-mobile` menjalankan Expo development server.

## 8. Database Persistence

Database menggunakan Docker named volume:

```yaml
volumes:
  yeon-postgres-data:
    name: yeon-postgres-data
```

Volume ini berfungsi untuk mempertahankan data PostgreSQL meskipun container dihentikan atau dibuat ulang.

Dengan demikian, data database tidak otomatis hilang ketika menjalankan:

```powershell
docker compose down
```

### Database Backup and Restore

Backup database disimpan di folder `database/`.

Jika konfigurasi restore otomatis menggunakan `/docker-entrypoint-initdb.d/` sudah dipasang, PostgreSQL akan menjalankan file inisialisasi saat pertama kali membuat database pada data directory yang masih kosong.

**Catatan:**
- Script restore harus sudah dikonfigurasi pada service PostgreSQL.
- File backup harus tersedia pada lokasi yang di-mount.
- Restore otomatis hanya berjalan ketika data directory PostgreSQL masih kosong.
- Jika volume sudah berisi database, script inisialisasi tidak dijalankan kembali secara otomatis.

## 9. Common Docker Commands

### Menjalankan seluruh aplikasi

```powershell
docker compose up -d
```

### Build ulang seluruh aplikasi

```powershell
docker compose up -d --build
```

### Build ulang backend saja

```powershell
docker compose up -d --build yeon-api
```

### Build ulang frontend saja

```powershell
docker compose up -d --build yeon-frontend
```

### Build ulang mobile saja

```powershell
docker compose up -d --build yeon-mobile
```

### Menghentikan seluruh container

```powershell
docker compose stop
```

### Menghapus container dan network Compose

```powershell
docker compose down
```

### Melihat container

```powershell
docker compose ps -a
```

### Melihat Docker images

```powershell
docker images
```

### Melihat Docker volumes

```powershell
docker volume ls
```

## 10. Important Notes

### Database Safety

Jangan menjalankan perintah berikut sembarangan:

```powershell
docker compose down -v
```

Opsi `-v` akan menghapus named volume yang digunakan PostgreSQL. Akibatnya, data database yang tersimpan di volume tersebut dapat hilang.

### Environment Security

Jangan mengunggah file berikut ke repository publik:

- `.env`
- `backend/.env`
- `frontend/.env.local`
- `mobile/.env`

Gunakan `.env.example` sebagai template konfigurasi tanpa credential asli.

Pastikan file environment sudah dimasukkan ke `.gitignore`.

### When Source Code Changes

Jika terdapat perubahan pada source code:

- Go Backend: rebuild service `yeon-api`.
- Next.js Frontend: rebuild service `yeon-frontend`.
- Mobile: rebuild service `yeon-mobile` jika perubahan membutuhkan instalasi dependency atau perubahan Docker image.

Perubahan konfigurasi dan source code mobile yang di-mount dapat terbaca langsung oleh Metro, tergantung jenis perubahan.

## 11. Troubleshooting

### Container tidak berjalan

Periksa status:

```powershell
docker compose ps -a
```

Lihat log service:

```powershell
docker compose logs --tail=100 yeon-api
```

### Database belum siap

Periksa:

```powershell
docker compose logs yeon-db
```

Pastikan healthcheck PostgreSQL berhasil.

### Port sudah digunakan

Jika port `3000`, `5433`, `8080`, atau `8081` sudah digunakan aplikasi lain, sesuaikan port mapping pada `compose.yaml`.

### Expo Tunnel Error

Periksa log:

```powershell
docker compose logs -f yeon-mobile
```

Pastikan package `@expo/ngrok` sudah tersedia pada image mobile dan koneksi internet dapat digunakan.

### Frontend tidak dapat mengakses Backend

Pastikan backend berjalan dan URL API frontend sesuai dengan konfigurasi:

```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

Untuk akses dari smartphone fisik, gunakan IP lokal komputer pada `EXPO_PUBLIC_API_URL`.

---

## 12. Quick Start

Untuk developer yang baru menerima project:

1. Install Docker Desktop.
2. Clone repository.
3. Siapkan file environment berdasarkan konfigurasi di atas.
4. Pastikan file backup database tersedia jika dibutuhkan.
5. Buka terminal pada folder utama project.
6. Jalankan:

```powershell
docker compose up -d --build
```

7. Periksa seluruh container:

```powershell
docker compose ps
```

8. Buka web melalui `http://localhost:3000`.
9. Akses mobile melalui QR code Expo Go.

**Yeon Photo Gallery — Development Environment**

Dengan Docker Compose, seluruh service dapat dikelola melalui satu konfigurasi terpusat sehingga proses setup environment untuk developer menjadi lebih konsisten.
