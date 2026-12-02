# bookrent-api
REST API for comic &amp; book rental built with Go, Gin, PostgreSQL, and GORM

Web API untuk rental komik/buku harus memiliki beberapa fitur sebagai berikut:

*   POST /users/register - Menyimpan data user baru
    
    *   Request body -> { name, email, password, phone, address }
        
    *   Response berupa message sukses dan data user yang berhasil disimpan (tanpa password). Jika request tidak valid atau email sudah terdaftar, response berisi message yang menjelaskan kesalahannya.
        
    *   Setelah sukses, sistem mengirim email konfirmasi registrasi (**Requirement 3**).
        
*   POST /users/login - Login untuk mendapatkan akses token
    
    *   Request body -> { email, password }
        
    *   Response berupa token JWT. Jika email atau password salah, response berisi message kesalahan.
        
*   GET /users/profile - Melihat data user yang sedang login, termasuk saldo
    
    *   Header -> Authorization: Bearer
        
    *   Response berupa data user dan saldo saat ini (tanpa password).
        
*   POST /users/topup - Menambah saldo user
    
    *   Header -> Authorization: Bearer
        
    *   Request body -> { amount }
        
    *   Response berupa message sukses dan saldo terbaru. Jika amount tidak valid (nol, negatif), response berisi message kesalahan.
        
    *   **Endpoint transaksi**, cocok untuk logrus + unit test dengan mock.
        
*   GET /categories - Menampilkan daftar kategori/genre (misalnya manga, novel, fantasi, romance)
    
    *   Response berupa list kategori.
        
*   GET /books - Menampilkan daftar komik/buku yang bisa disewa
    
    *   Query param opsional untuk filter, search, dan pagination, misalnya ?category=&type=comic|book&search=&page=&limit=
        
    *   Response berupa list buku beserta judul, penulis, kategori, harga sewa per hari, dan stok yang tersedia.
        
*   GET /books/:id - Menampilkan detail satu komik/buku
    
    *   Response berupa detail buku (judul, penulis, penerbit, kategori, sinopsis, harga sewa, stok). Jika tidak ditemukan, response 404.
        
*   POST /rentals - Menyewa satu atau lebih komik/buku
    
    *   Header -> Authorization: Bearer
        
    *   Request body -> { items: \[{ book\_id, quantity }\], rental\_days } (atau { start\_date, due\_date })
        
    *   Response berupa data rental yang berhasil dibuat (item, tanggal sewa, tanggal jatuh tempo, total biaya) dan saldo terbaru. Jika saldo tidak cukup, stok tidak tersedia, atau durasi tidak valid, response berisi message kesalahan.
        
    *   Sistem memotong saldo, mengurangi stok, dan mengirim email detail rental (**Requirement 3**).
        
    *   **Endpoint transaksi paling kritis**, wajib logrus + unit test dengan mock. Pemotongan saldo, pengurangan stok, dan pembuatan rental harus berjalan dalam satu DB transaction.
        
*   GET /rentals - Rental report: melihat riwayat rental milik user yang login
    
    *   Header -> Authorization: Bearer
        
    *   Response berupa list rental beserta item, tanggal sewa, jatuh tempo, status (misalnya active, returned), dan total biaya.
        
*   GET /rentals/:id - Detail satu rental
    
    *   Header -> Authorization: Bearer
        
    *   Response berupa detail rental beserta item-itemnya. User hanya boleh melihat rental miliknya sendiri, selain itu response 403 atau 404.
