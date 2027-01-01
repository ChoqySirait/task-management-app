package main

import (
	"log"
	"time"

	"task-management-backend/config"
	"task-management-backend/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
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

	var userIDs []uint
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
		userIDs = append(userIDs, user.ID)

		if result.RowsAffected == 0 {
			log.Printf("User sudah ada, dilewati: %s", item.Email)
			continue
		}
		log.Printf("User berhasil ditambahkan: %s (%s)", user.Name, user.Email)
	}

	if err := seedTasks(db, userIDs); err != nil {
		log.Fatalf("Gagal menambahkan contoh task: %v", err)
	}

	log.Println("Proses seed selesai.")
}

// seedTasks mengisi contoh task hanya jika tabel tasks masih kosong.
func seedTasks(db *gorm.DB, userIDs []uint) error {
	var total int64
	if err := db.Model(&models.Task{}).Count(&total).Error; err != nil {
		return err
	}
	if total > 0 {
		log.Println("Task sudah ada, contoh task dilewati")
		return nil
	}

	wib := time.FixedZone("WIB", 7*60*60)
	year, month, day := time.Now().In(wib).Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)

	description := func(text string) *string { return &text }

	tasks := []models.Task{
		{Title: "Merancang database", Description: description("Menyusun tabel users dan tasks beserta relasinya."), Status: models.StatusDone, Deadline: today.AddDate(0, 0, -2), AssigneeID: userIDs[0]},
		{Title: "Membuat API login", Description: description("Login dengan email dan password menggunakan JWT."), Status: models.StatusDone, Deadline: today.AddDate(0, 0, -1), AssigneeID: userIDs[1]},
		{Title: "Membuat halaman daftar task", Description: description("Menampilkan task dan mengubah statusnya."), Status: models.StatusInProgress, Deadline: today, AssigneeID: userIDs[2]},
		{Title: "Menguji API dengan Postman", Description: description("Mencoba semua endpoint, termasuk kasus gagal."), Status: models.StatusTodo, Deadline: today.AddDate(0, 0, 1), AssigneeID: userIDs[1]},
		{Title: "Menyiapkan presentasi proyek", Status: models.StatusTodo, Deadline: today.AddDate(0, 0, 3), AssigneeID: userIDs[0]},
	}
	if err := db.Create(&tasks).Error; err != nil {
		return err
	}
	log.Printf("%d contoh task berhasil ditambahkan", len(tasks))
	return nil
}
