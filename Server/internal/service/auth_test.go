package service

import (
	"errors"
	"testing"
	"time"

	"wf-server/internal/config"
	"wf-server/internal/model"
	"wf-server/internal/repository"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestBannedUserCannotLogin(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatal(err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("audit-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	user := model.User{
		Username:     "banned-user",
		Email:        "banned@example.invalid",
		PasswordHash: string(hash),
		IsBanned:     true,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	auth := NewAuthService(repository.NewUserRepo(db), config.JWTConfig{Secret: "test-secret", AccessTTL: time.Hour, RefreshTTL: time.Hour}, nil)
	if _, _, _, err := auth.Login(user.Username, "audit-password"); !errors.Is(err, ErrUserBanned) {
		t.Fatalf("Banned account login error = %v", err)
	}
}
