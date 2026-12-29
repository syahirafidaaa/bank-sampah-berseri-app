package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"bank-sampah-berseri/config"
	"bank-sampah-berseri/controllers"
	"bank-sampah-berseri/models"
	"bank-sampah-berseri/routes"
)

func main() {
	var cfg *config.DBConfig
	var err error

	// Jika ada env var DB_HOST (di Vercel), baca dari Environment Variables
	if os.Getenv("DB_HOST") != "" {
		cfg = &config.DBConfig{
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASS"),
			Name:     os.Getenv("DB_NAME"),
		}
	} else {
		// Fallback untuk pengembangan lokal
		cfg, err = config.LoadDBConfig("config.json")
		if err != nil {
			log.Fatal(err)
		}
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	log.Println("Koneksi database berhasil")

	// Catch-up iuran bulanan otomatis (Bab 5.7)
	if err := models.CatchUpIuranOtomatis(db); err != nil {
		log.Println("Peringatan catch-up iuran:", err)
	} else {
		log.Println("Pemeriksaan catch-up iuran bulanan selesai")
	}

	// Gunakan false di production (Vercel), true di lokal
	isDev := os.Getenv("DB_HOST") == ""
	views, err := controllers.NewRenderer("templates", isDev)
	if err != nil {
		log.Fatal("gagal memuat template: ", err)
	}

	// Ambil port dari Vercel (PORT), default ke 8080 di lokal
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           routes.New(db, views),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Server berjalan di http://localhost:%s\n", port)
	log.Fatal(srv.ListenAndServe())
}
