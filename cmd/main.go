package main

import (
	"nama_proyek/config"
	"nama_proyek/internal/modules/example"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. MEMUAT FILE .ENV PALING PERTAMA (Hanya 1x masuk memori)
	config.LoadEnv()

	app := gin.Default()
	app.RedirectTrailingSlash = false

	// Pengaturan CORS sudah mantap untuk web & mobile app
	corsConfig := cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           1 * time.Hour,
	}

	app.Use(cors.New(corsConfig))

	// 2. Hubungkan ke Database Neon secara aman
	db := config.ConnectDB()

	// Inisialisasi modul (Sangat rapi arsitekturnya!)
	exampleModule := example.InitModule(db)

	api := app.Group("/api")
	exampleModule.Routes(api)

	// 3. AMBIL PORT DARI MEMORI ENVIRONMENT (Menggunakan GetEnv yang baru)
	// Baris DB_URL dan JWT_SECRET dicopot dari sini karena sudah dipanggil di tempatnya masing-masing nanti
	port := config.GetEnv("PORT", "8000")

	// Jalankan aplikasi
	app.Run(":" + port)
}