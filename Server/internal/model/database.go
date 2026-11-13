package model

import (
	"wf-server/internal/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitDB(cfg config.DBConfig) (*gorm.DB, error) {
	logLevel := logger.Warn
	if cfg.Host == "localhost" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)

	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&User{},
		&Workflow{},
		&ModelRef{},
		&Comment{},
		&Like{},
		&Star{},
		&CivitaiFavorite{},
		&VerificationCode{},
		&ModelBlock{},
		&ModelSummary{},
		&ModelCatalog{},
		&ModelEmbedding{},
		&Conversation{},
		&ConversationMessage{},
		&ComfyGPTSettings{},
	)
}
