package config

import (
	"context"
	"log"
	"time"

	"edumatch/backend/internal/entities"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

func ConnectDatabase(cfg Config) (*gorm.DB, error) {
	logLevel := logger.Warn
	if cfg.AppEnv == "development" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

func ConnectRedis(ctx context.Context, cfg Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		log.Println("Redis is not running. Continuing without Redis...")
		return nil, nil
	}

	return client, nil
}

func AutoMigrate(db *gorm.DB) error {
	type migration struct {
		Version   string `gorm:"primaryKey;size:40"`
		AppliedAt time.Time
	}
	if err := db.AutoMigrate(&migration{}); err != nil {
		return err
	}
	if err := db.AutoMigrate(
		&entities.User{},
		&entities.Skill{},
		&entities.UserSkill{},
		&entities.Project{},
		&entities.ProjectRole{},
		&entities.RequiredSkill{},
		&entities.ProjectMember{},
		&entities.Application{},
		&entities.Invitation{},
		&entities.PeerReview{},
		&entities.SkillVerification{},
		&entities.TelegramAccount{},
		&entities.TelegramLinkToken{},
		&entities.Message{},
		&entities.Notification{},
		&entities.NotificationLog{},
		&entities.RefreshSession{},
		&entities.Favorite{},
	); err != nil {
		return err
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&migration{Version: "0001_edumatch_smart_builder", AppliedAt: time.Now().UTC()}).Error; err != nil {
		return err
	}
	return db.Exec(`UPDATE users SET rating = COALESCE((SELECT AVG(reliability)::numeric(5,2) FROM peer_reviews WHERE peer_reviews.reviewee_id = users.id), 0), reliability = COALESCE((SELECT AVG(reliability)::numeric(5,2) * 20 FROM peer_reviews WHERE peer_reviews.reviewee_id = users.id), 0)`).Error
}
