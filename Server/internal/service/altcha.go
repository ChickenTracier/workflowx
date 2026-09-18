package service

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"

	"wf-server/internal/config"

	altcha "github.com/altcha-org/altcha-lib-go/v2"
)

type AltchaService struct {
	cfg config.AltchaConfig
}

func NewAltchaService(cfg config.AltchaConfig) *AltchaService {
	return &AltchaService{cfg: cfg}
}

func (s *AltchaService) Enabled() bool {
	return s.cfg.Enabled
}

func (s *AltchaService) CreateChallenge() (string, error) {
	challenge, err := altcha.CreateChallenge(altcha.CreateChallengeOptions{
		Algorithm:              "PBKDF2/SHA-256",
		DeriveKey:              altcha.DeriveKeyPBKDF2(),
		HMACSignatureSecret:    s.cfg.HMACSecret,
		HMACKeySignatureSecret: s.cfg.HMACSecret,
		Cost:                   s.cfg.Cost,
		KeyLength:              32,
	})
	if err != nil {
		return "", fmt.Errorf("altcha create challenge: %w", err)
	}

	b, err := json.Marshal(challenge)
	if err != nil {
		return "", fmt.Errorf("altcha marshal challenge: %w", err)
	}

	return string(b), nil
}

func (s *AltchaService) VerifySolution(payloadJSON string) (bool, error) {
	decoded, err := base64.StdEncoding.DecodeString(payloadJSON)
	if err != nil {
		decoded, err = base64.RawURLEncoding.DecodeString(payloadJSON)
	}
	if err != nil {
		log.Printf("[altcha] base64 decode failed: %v", err)
	}

	if err == nil {
		payloadJSON = string(decoded)
	}

	var payload altcha.Payload
	if err := json.Unmarshal([]byte(payloadJSON), &payload); err != nil {
		log.Printf("[altcha] parse payload failed: %v | raw: %s", err, payloadJSON)
		return false, fmt.Errorf("altcha parse payload: %w", err)
	}

	log.Printf("[altcha] verify — algorithm: %s, counter: %d, time: %.0fms",
		payload.Challenge.Parameters.Algorithm,
		payload.Solution.Counter,
		payload.Solution.Time,
	)

	result, err := altcha.VerifySolution(altcha.VerifySolutionOptions{
		Challenge:              payload.Challenge,
		Solution:               payload.Solution,
		DeriveKey:              altcha.DeriveKeyPBKDF2(),
		HMACSignatureSecret:    s.cfg.HMACSecret,
		HMACKeySignatureSecret: s.cfg.HMACSecret,
	})
	if err != nil {
		log.Printf("[altcha] verify error: %v", err)
		return false, fmt.Errorf("altcha verify: %w", err)
	}

	if !result.Verified {
		log.Printf("[altcha] verify failed — expired=%t, invalidSig=%v, invalidSol=%v",
			result.Expired,
			result.InvalidSignature,
			result.InvalidSolution,
		)
	}
	return result.Verified, nil
}
