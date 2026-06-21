package config

import (
	"fmt"
	"go-rest-api/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := "host=localhost user=postgres password=secret dbname=book_db port=5432 sslmode=disable TimeZone=Asia/Jakarta"

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Gagal terhubung ke database! Periksa koneksi Anda.")
	}

	err = database.AutoMigrate(&models.Book{})
	if err != nil {
		fmt.Println("Gagal melakukan migrasi database:", err)
	}

	fmt.Println("Koneksi Database Berhasil & Migrasi Sukses!")
	DB = database
}
