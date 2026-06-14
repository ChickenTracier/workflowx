package service

import (
	"errors"
	"log"
	"time"

	"wf-server/internal/model"
	"wf-server/internal/repository"
	"wf-server/pkg/utils"

	"gorm.io/gorm"
)

var (
	ErrVerifyCodeInvalid  = errors.New("invalid or expired verification code")
	ErrVerifyCodeExpired  = errors.New("verification code expired")
)

type VerifyService struct {
	verifyRepo   *repository.VerifyRepo
	userRepo     *repository.UserRepo
	emailService *EmailService
}

func NewVerifyService(verifyRepo *repository.VerifyRepo, userRepo *repository.UserRepo, emailService *EmailService) *VerifyService {
	return &VerifyService{
		verifyRepo:   verifyRepo,
		userRepo:     userRepo,
		emailService: emailService,
	}
}

func (s *VerifyService) SendCode(email, typ string) error {
	if err := s.verifyRepo.InvalidatePrevious(email, typ); err != nil {
		return err
	}

	code, err := utils.GenerateVerificationCode()
	if err != nil {
		return err
	}

	vc := &model.VerificationCode{
		Email:     email,
		Code:      code,
		Type:      typ,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	if err := s.verifyRepo.Create(vc); err != nil {
		return err
	}

	if err := s.emailService.SendVerificationCode(email, code); err != nil {
		log.Printf("failed to send verification email to %s: %v", email, err)
	}

	return nil
}

func (s *VerifyService) VerifyEmail(email, code string) (bool, error) {
	vc, err := s.verifyRepo.FindValid(email, code, "register")
	if err != nil {
		return false, ErrVerifyCodeInvalid
	}

	if time.Now().After(vc.ExpiresAt) {
		return false, ErrVerifyCodeExpired
	}

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, ErrVerifyCodeInvalid
		}
		return false, err
	}

	if err := s.verifyRepo.InvalidateUsed(vc); err != nil {
		return false, err
	}

	if err := s.verifyRepo.MarkEmailVerified(user.ID); err != nil {
		return false, err
	}

	return true, nil
}

func (s *VerifyService) VerifyByCode(code string) (bool, error) {
	vc, err := s.verifyRepo.FindValidByCode(code, "register")
	if err != nil {
		return false, ErrVerifyCodeInvalid
	}

	if time.Now().After(vc.ExpiresAt) {
		return false, ErrVerifyCodeExpired
	}

	user, err := s.userRepo.FindByEmail(vc.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, ErrVerifyCodeInvalid
		}
		return false, err
	}

	if err := s.verifyRepo.InvalidateUsed(vc); err != nil {
		return false, err
	}

	if err := s.verifyRepo.MarkEmailVerified(user.ID); err != nil {
		return false, err
	}

	return true, nil
}
