// Creates optional local test accounts without creating projects or applications.
package main

import (
	"log"

	"edumatch/backend/internal/config"
	"edumatch/backend/internal/entities"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()
	if cfg.AppEnv != "development" && cfg.AppEnv != "test" {
		log.Fatal("test accounts are available only in development or test")
	}
	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		log.Fatal("cannot connect to database")
	}
	db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
	const password = "EduMatchTest123!"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		for _, account := range []struct{ name, email string }{
			{"Тестовый автор", "author.test@edumatch.local"},
			{"Тестовый студент", "student.test@edumatch.local"},
		} {
			var existing entities.User
			err := tx.Where("email = ?", account.email).First(&existing).Error
			if err == nil {
				if bcrypt.CompareHashAndPassword([]byte(existing.PasswordHash), []byte(password)) != nil {
					return gorm.ErrDuplicatedKey
				}
				continue
			}
			if err != gorm.ErrRecordNotFound {
				return err
			}
			user := entities.User{Name: account.name, Email: account.email, PasswordHash: string(hash), Role: entities.UserRoleStudent, HoursPerWeek: 10, Course: 1}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal("cannot create test accounts; check that migrations ran and the test emails are available")
	}
	log.Println("Local test accounts are ready. No projects were created.")
}
