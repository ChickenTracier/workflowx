package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"wf-server/internal/config"
	"wf-server/internal/model"
	"wf-server/internal/repository"
	"wf-server/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestBannedUserTokenIsRejected(t *testing.T) {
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
		Username:     "banned-token-user",
		Email:        "banned-token@example.invalid",
		PasswordHash: string(hash),
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	users := repository.NewUserRepo(db)
	auth := service.NewAuthService(users, config.JWTConfig{Secret: "test-secret", AccessTTL: time.Hour, RefreshTTL: time.Hour}, nil)
	_, token, _, err := auth.Login(user.Username, "audit-password")
	if err != nil {
		t.Fatal(err)
	}
	user.IsBanned = true
	if err := users.Update(&user); err != nil {
		t.Fatal(err)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/protected", Auth(auth), func(c *gin.Context) { c.Status(http.StatusOK) })
	router.GET("/optional", OptionalAuth(auth), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user_id": GetUserID(c)})
	})
	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("Banned token status = %d, want %d", response.Code, http.StatusForbidden)
	}

	request = httptest.NewRequest(http.MethodGet, "/optional", nil)
	request.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || response.Body.String() != `{"user_id":0}` {
		t.Fatalf("Optional auth accepted a banned token: %s", response.Body.String())
	}
}
