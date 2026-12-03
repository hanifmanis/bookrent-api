Justifikasi desain
------------------

### 1\. users dan customers dipisah

*   **users** = identitas login (email, password, role). **customers** = profil dan data bisnis (nama, telepon, alamat, saldo, status membership).
    
*   Alasan: kredensial dan data bisnis punya siklus hidup dan tingkat keamanan berbeda. Admin juga butuh akun login tapi bukan customer, jadi role ada di users dan hanya user ber-role customer punya baris di customers.
    
*   Relasi 1:1 dijaga dengan customers.user\_id UNIQUE.
    

### 2\. deposit\_transactions tabel sendiri

*   customers.deposit hanya menyimpan **angka akhir**. Tanpa riwayat, kamu tidak bisa menjawab "kenapa saldo saya jadi segini?".
    
*   Tabel ini adalah **ledger** (buku kas): setiap saldo berubah, satu baris baru ditambahkan, tidak pernah diubah atau dihapus. Ini yang membuat sistem bisa diaudit.
    
*   Satu customer punya banyak transaksi (1:N), jadi memang tidak bisa jadi kolom di customers.
    
*   type membedakan penyebab: topup, rental, refund, fine. amount positif untuk uang masuk, negatif untuk keluar.
    
*   Kolom customers.deposit tetap dipertahankan sebagai **saldo ter-cache**, supaya cek saldo tidak perlu SUM seluruh riwayat. Invarian yang harus selalu benar: deposit = SUM(amount) per customer.
    

### 3\. payments tabel sendiri

*   Rental dan pembayaran adalah **dua fakta berbeda**. Rental = "siapa meminjam apa kapan". Payment = "uang untuk rental itu: berapa, lewat apa, berhasil atau tidak".
    
*   Status keduanya bisa tidak sinkron: rental sudah dibuat tapi pembayaran pending atau failed. Kalau digabung, kamu tidak bisa merepresentasikan itu rapi.
    
*   Satu rental bisa punya lebih dari satu payment (retry setelah gagal, bayar denda terpisah), jadi relasinya 1:N.
    
*   method membuat desain terbuka untuk metode lain (deposit, transfer, e-wallet) tanpa ubah struktur.
    
*   Beda dengan deposit\_transactions: ledger mencatat **pergerakan saldo**, payments mencatat **pembayaran atas rental**. Untuk metode deposit, keduanya terisi, tetapi perspektifnya berbeda (satu untuk akuntansi saldo, satu untuk status transaksi rental).
    

### 4\. rentals dan rental\_items

*   Satu rental bisa memuat banyak buku. Kalau book\_id ada di rentals, satu transaksi hanya bisa satu buku, atau kolomnya harus diulang (book1, book2) yang melanggar 1NF.
    
*   **rentals (header):** hal yang berlaku untuk seluruh transaksi: customer, tanggal mulai, jatuh tempo, total, status.
    
*   **rental\_items (detail):** hal yang berlaku per buku: book\_id, fee, returned\_at. Karena itu pengembalian sebagian bisa dicatat.
    
*   Ini pola standar header-detail yang sama dengan order dan order\_items.
    

### 5\. books menyimpan stok, tanpa book\_copies

*   Untuk skala ini, owning\_stock dan available\_stock cukup dan lebih sederhana.
    
*   available\_stock dikurangi saat rental, ditambah saat return. Kalau nanti perlu melacak kondisi tiap eksemplar fisik, baru dipecah ke tabel copies.
    

### 6\. fee di rental\_items (snapshot harga)

*   books.rent\_fee adalah harga **saat ini** dan bisa berubah. rental\_items.fee adalah harga **saat transaksi**. Tanpa snapshot, naiknya harga hari ini akan mengubah nilai transaksi bulan lalu.
    

### 7\. publishers dan categories

*   Normalisasi: informasi penerbit dan kategori dipakai banyak buku, jadi disimpan sekali dan direferensikan. Ini mencegah anomali update (ganti nama penerbit di satu tempat saja).
    

### 8\. account\_payments dihapus

*   Tidak ada endpoint yang memakainya. Menyimpan rekening/e-wallet tersimpan adalah fitur yang tidak dibutuhkan, jadi diganti payments.method. Ini keputusan scope yang sengaja.
    

Simulasi flow
-------------

Data awal:

*   books: A (Rp5.000/hari, available 3), B (Rp7.000/hari, available 2)
    
*   Customer Budi, id 1, deposit 0
    

### Kasus 1: Register

TabelPerubahanusersinsert (email, password hash, role customer)customersinsert (user\_id = id user tadi, nama, telepon, alamat, deposit 0)

Dua insert dalam satu transaction. Kalau salah satu gagal, tidak ada akun setengah jadi. Setelah commit, kirim email konfirmasi._Kenapa masuk akal:_ pemisahan users/customers memungkinkan login dan profil dikelola terpisah.

### Kasus 2: Top up Rp50.000

TabelPerubahandeposit\_transactionsinsert (customer 1, +50.000, topup)customersdeposit 0 menjadi 50.000

_Kenapa masuk akal:_ saldo bisa dijelaskan dari riwayat; ledger dan saldo selalu konsisten karena satu transaction.

### Kasus 3: Sewa buku A dan B, 3 hari (total 36.000)

Semua dalam satu DB transaction:

LangkahTabelPerubahan1booksSELECT ... FOR UPDATE A dan B, cek available\_stock ≥ 12customerscek deposit ≥ 36.0003rentalsinsert (customer 1, active, start 2026-12-03, due 2026-12-06, total 36.000)4rental\_itemsinsert (rental 1, A, fee 15.000), (rental 1, B, fee 21.000)5booksavailable A: 3 menjadi 2, B: 2 menjadi 16customersdeposit 50.000 menjadi 14.0007deposit\_transactionsinsert (customer 1, -36.000, rental)8paymentsinsert (rental 1, 36.000, method deposit, status paid)

Setelah commit: kirim email detail rental di goroutine._Kenapa masuk akal:_ satu aksi user mengubah 6 tabel, dan harus semuanya berhasil atau tidak sama sekali. Row lock mencegah dua orang menyewa stok terakhir bersamaan. Header-detail menyimpan dua buku dalam satu transaksi, dan snapshot fee menjaga harga tetap walau rent\_fee berubah.

### Kasus 4: Saldo tidak cukup

Saldo 14.000, mau sewa total 36.000. Langkah 2 gagal, response 400, **tidak ada tabel yang berubah** (atau rollback). Tidak ada rental yang menggantung.

### Kasus 5: Admin mengubah harga buku A jadi Rp6.000

TabelPerubahanbooksrent\_fee A: 5.000 menjadi 6.000

rental\_items lama tidak berubah (fee tetap 15.000). _Kenapa masuk akal:_ inilah gunanya snapshot.

### Kasus 6: Budi mengembalikan buku A tepat waktu

TabelPerubahanrental\_itemsA.returned\_at diisibooksavailable A: 2 menjadi 3

rentals.status tetap active karena B belum kembali._Kenapa masuk akal:_ pengembalian sebagian hanya mungkin karena returned\_at ada di level item.

### Kasus 7: Buku B dikembalikan terlambat 2 hari (denda Rp2.000/hari)

TabelPerubahanrental\_itemsB.returned\_at diisibooksavailable B: 1 menjadi 2rentalsstatus active menjadi returned (semua item sudah kembali)customersdeposit dikurangi 4.000deposit\_transactionsinsert (customer 1, -4.000, fine)

_Kenapa masuk akal:_ denda adalah pergerakan saldo yang tidak berasal dari rental awal, dan ledger dengan type fine membuatnya terlihat jelas di riwayat. Catatan: payments untuk denda opsional, bisa kamu putuskan nanti.

### Kasus 8: Cek konsistensi

SELECT SUM(amount) FROM deposit\_transactions WHERE customer\_id = 1 = +50.000 - 36.000 - 4.000 = **10.000**, sama dengan customers.deposit. Kalau tidak sama, ada bug di logika transaksi.

Summary tiap tabel (cheatsheet)
---------------------------------------------------

*   **users**: siapa yang bisa login
    
*   **customers**: profil dan saldo penyewa
    
*   **books, categories, publishers**: katalog dan stok
    
*   **rentals + rental\_items**: transaksi sewa (header dan detail per buku)
    
*   **payments**: status pembayaran atas rental
    
*   **deposit\_transactions**: ledger saldo, jejak audit
    
Mengutamakan konsistensi pada transaksi. Semua alur uang dan stok dibungkus satu DB transaction dengan row lock, dan ledger menjadi bukti bahwa saldo selalu bisa dijelaskan.
