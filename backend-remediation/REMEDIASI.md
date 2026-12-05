# Remediasi EMBAK3

## Perubahan

| Area | Versi awal | Versi remediasi |
| --- | --- | --- |
| Materi dan LFI | Parameter `file` menentukan berkas lokal yang dibaca dan diproses sebagai template. | Allowlist memetakan persis `chap1.html` dan `chap2.html` ke data bab dalam aplikasi. Parameter hanya memilih entri. Satu template tetap merender judul dan teks dengan escaping bawaan Go. Kunci lain menghasilkan 404. |
| Validasi unggahan | Handler menerima berbagai format dan membaca isi tanpa batas ukuran total permintaan. | Server menerima satu lampiran pada field `assignment`, dengan ekstensi PDF, MIME yang dideteksi dari isi, dan penanda akhir PDF. Batas berkas 5 MiB, dengan tambahan 64 KiB untuk pembungkus multipart pada batas total permintaan. |
| Penyimpanan | Nama asli menjadi nama penyimpanan dan berkas dibuat dengan izin eksekusi. | Nama acak dibuat oleh server. Direktori privat dibuat dengan mode 0700, berkas dengan mode 0600 dan pembuatan eksklusif. Nama sama dapat dikumpulkan dua kali tanpa menimpa laporan pertama. |
| Penyajian | Handler unggahan memiliki jalur eksekusi CGI. | Handler unduh mencocokkan ID dan pemilik, lalu menyalin byte sebagai lampiran PDF dengan header nosniff. Server tidak menyediakan CGI atau direktori statis untuk laporan. |
| Routing | Rute terdaftar pada mux global dan server menerima handler nil. | Server memakai instance eksplisit dari `http.NewServeMux()` dan pola metode HTTP. Rute tak dikenal menghasilkan 404 dan metode yang tidak didukung pada rute terdaftar menghasilkan 405. Perbaikan LFI dan unggah diterapkan dalam handler masing-masing. |
| Akses kelas | Sejumlah handler dapat diakses tanpa sesi dan identitas berasal dari nama pengguna di cookie. | Materi, pengumpulan, dan unduhan memerlukan token sesi acak yang diverifikasi server. Kata sandi disimpan sebagai hash PBKDF2 dengan salt per akun. Pendaftaran nama yang sudah dipakai ditolak. |

## Menjalankan versi remediasi

Gunakan Go 1.24 atau versi lebih baru. Jalankan dari akar repositori.

```sh
cd backend-remediation
go run .
```

Buka http://127.0.0.1:8081 dan daftarkan akun mahasiswa. Server membuat direktori `laporan-privat` relatif terhadap direktori kerja. Formulir pengumpulan menampilkan tautan unduh setelah unggahan berhasil.

## Bukti pengujian

Dari direktori `backend-remediation`, jalankan perintah berikut.

```sh
go test -v ./...
go vet ./...
```

Kedua perintah lulus menggunakan Go 1.27.4. Pengujian menggunakan permintaan HTTP melalui mux aplikasi dan direktori penyimpanan sementara.

| Pengujian | Hasil teramati |
| --- | --- |
| Registrasi, login, dasbor, logout | Sesi valid membuka dasbor. Login dengan kata sandi keliru menghasilkan 401. Token lama kehilangan akses setelah logout. |
| Materi | Kedua bab resmi menghasilkan 200 dengan judul yang sesuai. Kunci kosong dan nama di luar allowlist menghasilkan 404. Akses tanpa sesi diarahkan ke halaman masuk. |
| Unggahan yang ditolak | Ekstensi di luar allowlist, isi teks biasa dengan ekstensi PDF, dan penanda akhir yang hilang menghasilkan 415. Pelanggaran batas berkas maupun batas permintaan menghasilkan 413. Direktori penyimpanan tetap kosong. |
| Unggahan yang diterima | Dua sampel berpenanda PDF dengan nama asli sama menghasilkan dua berkas berbeda dengan izin 0600. Pemilik menerima byte yang sama sebagai lampiran. Akun lain mendapat 404. |
| Routing | Metode GET pada endpoint pengumpulan menghasilkan 405. Rute yang tidak terdaftar menghasilkan 404. |

## Batas verifikasi

Pemeriksaan PDF mengenali format dasar. Pemeriksaan ini tidak memvalidasi seluruh struktur dokumen atau memindai malware. Uji otomatis menggunakan sampel penanda PDF dan memeriksa respons HTTP, tanpa membuka dokumen di pembaca PDF atau menjalankan browser. Akun, sesi, dan indeks kepemilikan tersimpan dalam memori selama proses berjalan. Setelah restart, berkas lama masih ada di disk tetapi link unduh lamanya tidak lagi tersedia.
