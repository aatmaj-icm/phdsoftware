package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"phdsoftware/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type ctxKey struct{}

type Claims struct {
	UserID uint   `json:"uid"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Name   string `json:"name"`
	jwt.RegisteredClaims
}

func Login(db *gorm.DB, secret, email, password string) (string, models.PublicUser, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var user models.User
	err := db.Where("LOWER(email) = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", models.PublicUser{}, errInvalid
	}
	if err != nil {
		return "", models.PublicUser{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", models.PublicUser{}, errInvalid
	}
	token, err := Sign(secret, user)
	if err != nil {
		return "", models.PublicUser{}, err
	}
	return token, user.Public(), nil
}

var errInvalid = errors.New("invalid credentials")

func InvalidCredentials() error { return errInvalid }

func IsInvalid(err error) bool { return errors.Is(err, errInvalid) }

func Sign(secret string, user models.User) (string, error) {
	claims := Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		Name:   user.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.Email,
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(24 * time.Hour)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(secret))
}

func Parse(secret, raw string) (models.PublicUser, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return models.PublicUser{}, errors.New("invalid token")
	}
	return models.PublicUser{ID: claims.UserID, Email: claims.Email, Role: claims.Role, Name: claims.Name}, nil
}

func Middleware(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				writeAuthError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			user, err := Parse(secret, strings.TrimSpace(strings.TrimPrefix(h, "Bearer ")))
			if err != nil || user.ID == 0 || user.Role == "" {
				writeAuthError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			ctx := context.WithValue(r.Context(), ctxKey{}, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Current(r *http.Request) models.PublicUser {
	u, _ := r.Context().Value(ctxKey{}).(models.PublicUser)
	return u
}

func Require(roles ...string) func(http.Handler) http.Handler {
	allowed := map[string]bool{}
	for _, role := range roles {
		allowed[role] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !allowed[Current(r).Role] {
				writeAuthError(w, http.StatusForbidden, "forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`{"error":"` + msg + `"}`))
}
