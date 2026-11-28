package services

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/0x-ximon/portman/api/repositories"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type ClaimsKey struct{}

type Claims struct {
	jwt.RegisteredClaims
	ID            uuid.UUID             `json:"id"`
	EmailAddress  string                `json:"email"`
	WalletAddress string                `json:"wallet"`
	Role          repositories.UserRole `json:"role"`
}

func GenerateOTP(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	var otp strings.Builder
	for i := range length {
		digit := bytes[i] % 10
		fmt.Fprintf(&otp, "%d", digit)
	}

	return otp.String(), nil
}

func GenerateJWT(user *repositories.User) (string, error) {
	jwtSecret, ok := os.LookupEnv("JWT_SECRET")
	if !ok {
		return "", fmt.Errorf("JWT_SECRET environment variable not set")
	}

	t := time.Now().Add(24 * time.Hour)
	if os.Getenv("ENV") == "dev" {
		t.Add(10e3 * time.Hour)
	}

	expirationTime := jwt.NewNumericDate(t)
	claims := &Claims{
		ID:            user.ID,
		Role:          user.Role,
		WalletAddress: user.WalletAddress,
		EmailAddress:  user.EmailAddress,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: expirationTime,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

func ValidateJWT(tokenString string) (*Claims, error) {
	jwtKey, ok := os.LookupEnv("JWT_SECRET")
	if !ok {
		return nil, fmt.Errorf("JWT_SECRET environment variable not set")
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return []byte(jwtKey), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("token is invalid")
	}

	return claims, nil
}

func GenerateKey(email string) (string, error) {
	secret, ok := os.LookupEnv("SYSTEM_SECRET")
	if !ok {
		return "", fmt.Errorf("SYSTEM_SECRET environment variable not set")
	}

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(email))

	return hex.EncodeToString(h.Sum(nil)), nil
}

func GenerateSecret() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

func GenerateURL(session string) (*url.URL, error) {
	base, ok := os.LookupEnv("BASE")
	if !ok {
		return nil, fmt.Errorf("BASE is not set")
	}

	path, err := url.JoinPath(base, "auth", session)
	if err != nil {
		return nil, err
	}

	url, err := url.Parse(path)
	if err != nil {
		return nil, err
	}

	return url, nil
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func ValidateHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
