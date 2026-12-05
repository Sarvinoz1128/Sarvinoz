# Xususiy Maktablar Platformasi

Hududlardagi xususiy maktablarni lokatsiya, markaziy joylashuv, kontrakt narxlari, sharoitlar va ta'lim sifati bo'yicha topish hamda solishtirish platformasi.

## Texnologiyalar
- **Backend:** Go (`net/http`, pure-Go SQLite `modernc.org/sqlite`)
- **Frontend:** Svelte 5 + Vite
- **Ma'lumotlar bazasi:** SQLite (`maktablar.db` avtomatik yaratiladi va boshlang'ich ma'lumotlar bilan to'ldiriladi)

## Ishga tushirish

### 1. Backend (Go + SQLite)
Talab: Go 1.22+ o'rnatilgan bo'lishi kerak.

```bash
cd backend
go mod tidy
go run .
```

Backend serveri `http://localhost:8080` da ishga tushadi.

Testlarni ishga tushirish:
```bash
cd backend
go test ./...
```

### 2. Frontend (Svelte)
```bash
cd frontend
npm install
npm run dev
```

Frontend `http://localhost:5173` da ishga tushadi va `/api` so'rovlarini avtomatik ravishda `http://localhost:8080` ga yo'naltiradi.

Ishlab chiqarish (production) build:
```bash
cd frontend
npm run build
```
Agar `frontend/dist` yaratilgan bo'lsa, Go backend uni avtomatik ravishda `http://localhost:8080` dan ham xizmat qiladi.

## Sinov hisoblari
- **Admin:** `admin@maktab.uz` / `admin123`
- **Foydalanuvchi:** `otaona@maktab.uz` / `user123`
