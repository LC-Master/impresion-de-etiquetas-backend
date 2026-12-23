package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lc-Master/impresion-etiquetas/internal/config"
	"github.com/lc-Master/impresion-etiquetas/internal/domain"
	"github.com/lc-Master/impresion-etiquetas/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	HasUsers(ctx context.Context) (bool, error)
	Login(ctx context.Context, username, password string) (*domain.AuthLoginResult, error)
	ParseToken(tokenString string) (*domain.AuthClaims, error)
	VerifyActiveUser(ctx context.Context, userID domain.UUID) (*domain.User, error)
	GetProfile(ctx context.Context, userID domain.UUID) (*domain.UserProfileResponse, error)
	SaveSecurityQuestions(ctx context.Context, userID domain.UUID, items []domain.SecurityQuestionInput) error
	GetRecoveryQuestions(ctx context.Context, username string) ([]domain.PublicSecurityQuestion, error)
	ResetPasswordWithSecurityQuestions(ctx context.Context, username string, answers []string, newPassword string) error
}

type authService struct {
	users       repository.UserRepository
	secret      []byte
	ttl         time.Duration
	bootstrapMu sync.Mutex
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

func NewAuthService(users repository.UserRepository, cfg config.JwtConfig) AuthService {
	ttl := time.Duration(cfg.AccessExpiryMinutes) * time.Minute
	if ttl < 8*time.Hour {
		if cfg.RefreshExpiryDays > 0 {
			ttl = time.Duration(cfg.RefreshExpiryDays) * 24 * time.Hour
		} else {
			ttl = 8 * time.Hour
		}
	}
	return &authService{
		users:  users,
		secret: []byte(cfg.Secret),
		ttl:    ttl,
	}
}

func (s *authService) HasUsers(ctx context.Context) (bool, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	count, err := s.users.CountUsers(dbCtx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *authService) Login(ctx context.Context, username, password string) (*domain.AuthLoginResult, error) {
	cleanUser := strings.ToLower(strings.TrimSpace(username))
	if cleanUser == "" || password == "" {
		return nil, domain.ErrInvalidCredentials
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	totalUsers, err := s.users.CountUsers(dbCtx)
	if err != nil {
		return nil, err
	}

	isFirstUser := false
	var user *domain.User

	if totalUsers == 0 {
		s.bootstrapMu.Lock()
		recheckCount, recheckErr := s.users.CountUsers(dbCtx)
		if recheckErr != nil {
			s.bootstrapMu.Unlock()
			return nil, recheckErr
		}
		if recheckCount == 0 {
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				s.bootstrapMu.Unlock()
				return nil, err
			}
			newUser := &domain.User{
				ID:           domain.NewUUID(),
				Username:     cleanUser,
				FullName:     cleanUser,
				PasswordHash: string(hashedPassword),
				Role:         domain.RoleAdmin,
				IsActive:     true,
			}
			if err := s.users.CreateUser(dbCtx, newUser); err != nil {
				s.bootstrapMu.Unlock()
				return nil, err
			}
			s.bootstrapMu.Unlock()
			user = newUser
			isFirstUser = true
		} else {
			s.bootstrapMu.Unlock()
			existing, err := s.users.FindActiveByUsername(dbCtx, cleanUser)
			if err != nil {
				if errors.Is(err, domain.ErrNotFound) {
					return nil, domain.ErrInvalidCredentials
				}
				return nil, err
			}
			if err := bcrypt.CompareHashAndPassword([]byte(existing.PasswordHash), []byte(password)); err != nil {
				return nil, domain.ErrInvalidCredentials
			}
			user = existing
		}
	} else {
		existing, err := s.users.FindActiveByUsername(dbCtx, cleanUser)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil, domain.ErrInvalidCredentials
			}
			return nil, err
		}
		if err := bcrypt.CompareHashAndPassword([]byte(existing.PasswordHash), []byte(password)); err != nil {
			return nil, domain.ErrInvalidCredentials
		}
		user = existing
	}

	questionCount := 0
	if !isFirstUser {
		count, err := s.users.CountSecurityQuestions(dbCtx, user.ID)
		if err == nil {
			questionCount = count
		}
	}

	now := time.Now().UTC()
	claims := domain.AuthClaims{
		UserID:   user.ID,
		Username: user.Username,
		FullName: user.FullName,
		Role:     user.Role,
		Iat:      now.Unix(),
		Exp:      now.Add(s.ttl).Unix(),
	}

	token, err := s.signClaims(claims)
	if err != nil {
		return nil, err
	}

	return &domain.AuthLoginResult{
		Token:                  token,
		User:                   user,
		IsFirstUser:            isFirstUser,
		NeedsSecurityQuestions: questionCount < 3,
	}, nil
}

func (s *authService) ParseToken(tokenString string) (*domain.AuthClaims, error) {
	parts := strings.Split(strings.TrimSpace(tokenString), ".")
	if len(parts) != 3 {
		return nil, domain.ErrInvalidCredentials
	}

	signingInput := parts[0] + "." + parts[1]
	expectedSig := s.computeSignature(signingInput)
	actualSig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(expectedSig, actualSig) {
		return nil, domain.ErrInvalidCredentials
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	var hdr jwtHeader
	if err := json.Unmarshal(headerBytes, &hdr); err != nil || hdr.Alg != "HS256" {
		return nil, domain.ErrInvalidCredentials
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	var claims domain.AuthClaims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	if claims.UserID.IsZero() || claims.Exp <= time.Now().UTC().Unix() {
		return nil, domain.ErrInvalidCredentials
	}

	return &claims, nil
}

func (s *authService) VerifyActiveUser(ctx context.Context, userID domain.UUID) (*domain.User, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return s.users.FindActiveByID(dbCtx, userID)
}

func (s *authService) GetProfile(ctx context.Context, userID domain.UUID) (*domain.UserProfileResponse, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	user, err := s.users.FindActiveByID(dbCtx, userID)
	if err != nil {
		return nil, err
	}

	count, err := s.users.CountSecurityQuestions(dbCtx, user.ID)
	if err != nil {
		count = 0
	}

	return &domain.UserProfileResponse{
		User:                   user,
		NeedsSecurityQuestions: count < 3,
	}, nil
}

func (s *authService) SaveSecurityQuestions(ctx context.Context, userID domain.UUID, items []domain.SecurityQuestionInput) error {
	if len(items) != 3 {
		return fmt.Errorf("%w: debes configurar exactamente 3 preguntas de seguridad", domain.ErrInvalidInput)
	}

	seen := make(map[string]struct{}, 3)
	records := make([]domain.UserSecurityQuestion, 0, 3)

	for i, item := range items {
		q := strings.TrimSpace(item.Question)
		a := normalizeSecurityAnswer(item.Answer)
		if q == "" || a == "" {
			return fmt.Errorf("%w: todas las preguntas y respuestas son obligatorias", domain.ErrInvalidInput)
		}
		key := strings.ToLower(q)
		if _, dup := seen[key]; dup {
			return fmt.Errorf("%w: las 3 preguntas de seguridad deben ser diferentes", domain.ErrInvalidInput)
		}
		seen[key] = struct{}{}

		hash, err := bcrypt.GenerateFromPassword([]byte(a), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		records = append(records, domain.UserSecurityQuestion{
			UserID:        userID,
			QuestionOrder: i + 1,
			Question:      q,
			AnswerHash:    string(hash),
		})
	}

	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return s.users.ReplaceSecurityQuestions(dbCtx, userID, records)
}

func (s *authService) GetRecoveryQuestions(ctx context.Context, username string) ([]domain.PublicSecurityQuestion, error) {
	cleanUser := strings.TrimSpace(username)
	if cleanUser == "" {
		return nil, fmt.Errorf("%w: debes ingresar tu nombre de usuario", domain.ErrInvalidInput)
	}

	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	user, err := s.users.FindActiveByUsername(dbCtx, cleanUser)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrSecurityQuestionsNotSet
		}
		return nil, err
	}

	saved, err := s.users.ListSecurityQuestions(dbCtx, user.ID)
	if err != nil {
		return nil, err
	}
	if len(saved) != 3 {
		return nil, domain.ErrSecurityQuestionsNotSet
	}

	result := make([]domain.PublicSecurityQuestion, 0, 3)
	for _, q := range saved {
		result = append(result, domain.PublicSecurityQuestion{
			QuestionOrder: q.QuestionOrder,
			Question:      q.Question,
		})
	}
	return result, nil
}

func (s *authService) ResetPasswordWithSecurityQuestions(ctx context.Context, username string, answers []string, newPassword string) error {
	cleanUser := strings.TrimSpace(username)
	if cleanUser == "" || len(answers) != 3 || strings.TrimSpace(newPassword) == "" {
		return fmt.Errorf("%w: completa todos los campos para restablecer la contraseña", domain.ErrInvalidInput)
	}

	dbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	user, err := s.users.FindActiveByUsername(dbCtx, cleanUser)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrSecurityQuestionsNotSet
		}
		return err
	}

	saved, err := s.users.ListSecurityQuestions(dbCtx, user.ID)
	if err != nil {
		return err
	}
	if len(saved) != 3 {
		return domain.ErrSecurityQuestionsNotSet
	}

	for i := 0; i < 3; i++ {
		normalized := normalizeSecurityAnswer(answers[i])
		if err := bcrypt.CompareHashAndPassword([]byte(saved[i].AnswerHash), []byte(normalized)); err != nil {
			return domain.ErrSecurityAnswersInvalid
		}
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return s.users.UpdatePasswordHash(dbCtx, user.ID, string(newHash))
}

func normalizeSecurityAnswer(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

func (s *authService) signClaims(claims domain.AuthClaims) (string, error) {
	headerBytes, err := json.Marshal(jwtHeader{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", err
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	encodedHeader := base64.RawURLEncoding.EncodeToString(headerBytes)
	encodedPayload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := encodedHeader + "." + encodedPayload
	sig := s.computeSignature(signingInput)
	encodedSig := base64.RawURLEncoding.EncodeToString(sig)

	return signingInput + "." + encodedSig, nil
}

func (s *authService) computeSignature(signingInput string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(signingInput))
	return mac.Sum(nil)
}
