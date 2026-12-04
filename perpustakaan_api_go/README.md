# REST API Perpustakaan (Go)

Contoh ini menyediakan dua server terpisah dengan 5 entity: Authors, Books, Categories, Members, dan Loans.

- `stdlib/`: menggunakan `net/http` bawaan Go, port 8080.
- `gin/`: menggunakan framework Gin, port 8081.

Masing-masing entity memiliki CRUD:

- GET `/entity` - daftar data
- GET `/entity/:id` - detail data
- POST `/entity` - tambah data
- PUT `/entity/:id` - ubah data
- DELETE `/entity/:id` - hapus data

Data disimpan sementara di RAM, jadi akan hilang saat server dimatikan.

## Jalankan net/http

```bash
cd stdlib
go run .
```

## Jalankan Gin

```bash
cd gin
go mod tidy
go run .
```

## Contoh request (port 8081; untuk Gin gunakan 8081)

Tambah author:

```bash
curl -X POST http://localhost:8081/authors -H "Content-Type: application/json" -d "{\"name\":\"Andrea Hirata\",\"bio\":\"Penulis Indonesia\"}"
```

Tambah category:

```bash
curl -X POST http://localhost:8081/categories -H "Content-Type: application/json" -d "{\"name\":\"Novel\",\"description\":\"Buku fiksi\"}"
```

Tambah book:

```bash
curl -X POST http://localhost:8081/books -H "Content-Type: application/json" -d "{\"title\":\"Laskar Pelangi\",\"author_id\":1,\"category_id\":1,\"year\":2005}"
```

Tambah member:

```bash
curl -X POST http://localhost:8081/members -H "Content-Type: application/json" -d "{\"name\":\"Budi\",\"email\":\"budi@example.com\"}"
```

Tambah loan:

```bash
curl -X POST http://localhost:8081/loans -H "Content-Type: application/json" -d "{\"book_id\":1,\"member_id\":1,\"loan_date\":\"2026-12-04\",\"return_date\":\"2026-12-11\",\"status\":\"borrowed\"}"
```

Lihat daftar:

```bash
curl http://localhost:8081/books
curl http://localhost:8081/books/1
```
