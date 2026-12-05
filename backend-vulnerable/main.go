package main

import (
	"log"
	"net/http"
	"os"
)

func initSetup() {
	os.MkdirAll("materials", 0755)
	os.MkdirAll("uploads", 0755)
	os.WriteFile("materials/chap1.html", []byte("<h3>Bab 1 · Kuadrat terkecil nonlinear</h3><p>Metode Gauss–Newton memperkirakan parameter model nonlinear dengan menyelesaikan serangkaian masalah kuadrat terkecil linear. Setiap langkah memperbarui parameter agar prediksi model lebih dekat dengan data.</p><p><small>Materi kelas {{.CourseName}} · Diakses oleh: {{.User}}</small></p>"), 0644)
	os.WriteFile("materials/chap2.html", []byte("<h3>Bab 2 · Pencocokan kurva</h3><p>Pada data percobaan, kita dapat mencocokkan kurva eksponensial dengan memilih parameter yang meminimalkan jumlah kuadrat selisih antara pengukuran dan prediksi. Pola selisih tersebut membantu kita menilai kecocokan model.</p><p><small>Materi kelas {{.CourseName}} · Diakses oleh: {{.User}}</small></p>"), 0644)
	os.WriteFile("secret.env", []byte("DB_PASSWORD=moodle_prod_99812\nAPI_SECRET=sk-live-vulnerable-key"), 0600)
}

func main() {
	initSetup()

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/logout", logoutHandler)
	http.HandleFunc("/dashboard", dashboardHandler)

	// Vulnerability 1: Local File Inclusion
	http.HandleFunc("/material", materialHandler)

	// Vulnerability 2: Insecure File Upload
	http.HandleFunc("/assignment/upload", uploadHandler)
	http.HandleFunc("/uploads/", uploadsServeHandler)

	log.Println("EMBAK3 berjalan di http://0.0.0.0:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
