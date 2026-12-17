# todo-go-app

Aplikasi todo sederhana dengan Go dan MySQL, dijalankan lewat Docker Compose.

## Menjalankan

```bash
cp .env.example .env   # ganti DB_PASS dengan password yang kuat
docker compose up -d --build
```

Buka http://localhost:8080.

## Struktur proyek todo-app

| Berkas | Fungsi |
|---|---|
| `main.go` | Server HTTP dan akses MySQL |
| `templates/index.html` | Tampilan daftar todo |
| `Dockerfile` | Build multi-stage image Go |
| `compose.yaml` | Menjalankan app dan MySQL |
| `.env.example` | Contoh variabel lingkungan |
