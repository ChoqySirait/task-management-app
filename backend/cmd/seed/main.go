package main

import (
	"log"

	"task-management-backend/config"
	"task-management-backend/models"

	"golang.org/x/crypto/bcrypt"
)

type seedUser struct {
	Name  string
	Email string
}

func main() {
	cfg := config.Load()

	db, err := config.ConnectDatabase(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Gagal membuat hash password: %v", err)
	}

	users := []seedUser{
		{Name: "Choqy Sirait", Email: "choqy@example.com"},
		{Name: "Andi Pratama", Email: "andi@example.com"},
		{Name: "Siti Rahma", Email: "siti@example.com"},
	}

	for _, item := range users {
		user := models.User{
			Name:         item.Name,
			Email:        item.Email,
			PasswordHash: string(passwordHash),
		}
		result := db.Where("email = ?", item.Email).FirstOrCreate(&user)
		if result.Error != nil {
			log.Fatalf("Gagal menambahkan user %s: %v", item.Email, result.Error)
		}
		if result.RowsAffected == 0 {
			log.Printf("User sudah ada, dilewati: %s", item.Email)
			continue
		}
		log.Printf("User berhasil ditambahkan: %s (%s)", user.Name, user.Email)
	}

	log.Println("Proses seed selesai.")
}
