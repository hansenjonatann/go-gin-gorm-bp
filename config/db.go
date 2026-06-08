package config

import (
	"log"
	"nama_proyek/internal/entity"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDB() *gorm.DB {
	// get env with database key
	dsn := GetEnv("DB_URL", "")
	if dsn == "" {
		log.Fatal("Error: DB_URL tidak ditemukan atau kosong di file .env!")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal terhubung ke database Neon: %v", err)
	}

	if err != nil {
		panic("Error connecting to database!")
	}

	// fill with Models as parameter 
	db.AutoMigrate(&entity.Example{})

	return db

}