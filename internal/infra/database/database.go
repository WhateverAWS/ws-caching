package database

import (
	"fmt"
	"ws-caching/internal/domain/entity"
	"ws-caching/internal/infra/env"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewConnection(env *env.Env) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=Asia/Jakarta",
		env.DBHost,
		env.DBUsername,
		env.DBPassword,
		env.DBName,
		env.DBPort,
	)

	fmt.Println(dsn)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, err
	}

	Migrate(db)

	return db, nil
}

func Migrate(db *gorm.DB) error {
	return db.Debug().AutoMigrate(
		&entity.Book{},
	)
}

func StartTransaction(db *gorm.DB) *gorm.DB {
	return db.Begin()
}

func CommitTransaction(tx *gorm.DB) error {
	return tx.Commit().Error
}

func RollbackTransaction(tx *gorm.DB) error {
	return tx.Rollback().Error
}