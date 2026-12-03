# bookrent-api
REST API for comic &amp; book rental built with Go, Gin, PostgreSQL, and GORM

Web API untuk rental komik/buku harus memiliki beberapa fitur sebagai berikut:

*   POST /users/register - Menyimpan data user baru
    
    *   Request body -> { name, email, password, phone, address }
      
    *   Menulis ke dua tabel: users (email, password hash, role = customer) dan customers (name, phone, address, deposit = 0), dalam satu DB transaction.  
        
    *   Response berupa message sukses dan data user yang berhasil disimpan (tanpa password). Jika request tidak valid atau email sudah terdaftar, response berisi message yang menjelaskan kesalahannya.
        
    *   Setelah sukses, sistem mengirim email konfirmasi registrasi (**Requirement 3**).
        
*   POST /users/login - Login untuk mendapatkan akses token
    
    *   Request body -> { email, password }
        
    *   Response berupa token JWT. Jika email atau password salah, response berisi message kesalahan.
 
    *   Isi JWT sebaiknya memuat user\_id, customer\_id, dan role, supaya endpoint lain tidak perlu query tambahan.
        
*   GET /users/profile - Melihat data user yang sedang login, termasuk saldo
    
    *   Header -> Authorization: Bearer
        
    *   Response berupa data user dan saldo saat ini (tanpa password).
 
    *   Response menggabungkan users.email dengan data customers (name, phone, address, deposit, membership\_status)
        
*   POST /users/topup - Menambah saldo user
    
    *   Header -> Authorization: Bearer
        
    *   Request body -> { amount }
        
    *   Response berupa message sukses dan saldo terbaru. Jika amount tidak valid (nol, negatif), response berisi message kesalahan.
 
    *   Menulis ke dua tabel dalam satu transaction: insert deposit\_transactions (type = topup, amount positif) dan update customers.deposit
        
    *   **Endpoint transaksi**, cocok untuk logrus + unit test dengan mock.
        
*   GET /books - Menampilkan daftar komik/buku yang bisa disewa
        
    *   Response berupa list buku beserta judul, penulis, kategori, harga sewa per hari, dan stok yang tersedia.
 
    *   Pembedaan komik vs novel cukup lewat category.
        
*   GET /books/:id - Menampilkan detail satu komik/buku
    
    *   Response berupa detail buku (judul, penulis, penerbit, kategori, sinopsis, harga sewa, stok). Jika tidak ditemukan, response 404.
 
    *   Pembedaan komik vs novel cukup lewat category.
 
    *   Response menyertakan publisher (nama), category, rent\_fee, dan available\_stock.
    
*   POST /rentals - Menyewa satu atau lebih komik/buku
    
    *   Header -> Authorization: Bearer
        
    *   Request body -> { items: \[{ book\_id, quantity }\], rental\_days } (atau { start\_date, due\_date })
        
    *   Response berupa data rental yang berhasil dibuat (item, tanggal sewa, tanggal jatuh tempo, total biaya) dan saldo terbaru. Jika saldo tidak cukup, stok tidak tersedia, atau durasi tidak valid, response berisi message kesalahan.
        
    *   Sistem memotong saldo, mengurangi stok, dan mengirim email detail rental (**Requirement 3**).
        
    *   **Endpoint transaksi paling kritis**, wajib logrus + unit test dengan mock. Pemotongan saldo, pengurangan stok, dan pembuatan rental harus berjalan dalam satu DB transaction.
        
*   GET /rentals - Rental report: melihat riwayat rental milik user yang login
    
    *   Header -> Authorization: Bearer
        
    *   Response berupa list rental beserta item, tanggal sewa, jatuh tempo, status (misalnya active, returned), dan total biaya.

    *   Tambah filter ?status=active|returned.
    
    *   Setiap item menampilkan returned\_at.
        
*   GET /rentals/:id - Detail satu rental
    
    *   Header -> Authorization: Bearer
        
    *   Response berupa detail rental beserta item-itemnya. User hanya boleh melihat rental miliknya sendiri, selain itu response 403 atau 404.

    *   Response menyertakan item, returned\_at per item, dan data payment-nya.
    
    *   Rental milik user lain: 403 atau 404.

*   PATCH /rentals/:id/return

    *   Available\_stock bertambah, returned\_at terisi. (returned\_at per item, ledger bertipe fine).
        
    *   Request: { book\_ids: \[..\] } untuk pengembalian sebagian, atau kosong untuk kembalikan semua.
        
    *   Efek: isi rental\_items.returned\_at, tambah books.available\_stock, update rentals.status jika semua item kembali, dan jika terlambat potong saldo lewat deposit\_transactions (type = fine).
        
    *   Tarif denda per hari tidak punya kolom, jadi simpan sebagai konstanta/config.
        
    *   Ini kandidat ketiga untuk logrus dan unit test kalau waktunya cukup, karena mengubah saldo dan stok.

**Endpoint dengan priority medium :**

*   GET /users/deposit-history
  
    *   Menampilkan isi deposit\_transactions milik user.

**Endpoint dengan priority low :**

*   GET /categories - Menampilkan daftar kategori/genre (misalnya manga, novel, fantasi, romance)
    
    *   Response berupa list kategori.

### Catatan non-fungsional

*   **Logrus dan unit test mock:**  pada endpoint POST /rentals dan (kalau semapat) POST /users/topup. Skenario minimal: sukses, saldo kurang, stok habis, amount tidak valid. Mock di layer repository supaya logika transaksi bisa diuji tanpa database.
    
*   **Swagger:** semua endpoint di atas, dengan security scheme Bearer JWT dan error code 400, 401, 403, 404, 409, 500.
    
*   **Email (Requirement 3):** registrasi berhasil dan rental berhasil, dikirim setelah commit dan di goroutine. Email pengembalian opsional.
    
*   **Enum status:** rentals (active, returned), payments (pending, paid, failed), deposit\_transactions type (topup, rental, refund, fine). Definisikan sebagai konstanta di Go dan tulis di Swagger.
