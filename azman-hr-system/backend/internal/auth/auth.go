package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/dgrijalva/jwt-go"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	secretKey            = []byte("your_secret_key") // Change this to a secure key
)

// User represents an HR user in the system
type User struct {
	Username string
	Password string
}

// TokenResponse represents the response containing the JWT token
type TokenResponse struct {
	Token string `json:"token"`
}

// GenerateToken generates a new JWT token for the authenticated user
func GenerateToken(username string) (string, error) {
	claims := jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(), // Token valid for 24 hours
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secretKey)
}

// Authenticate checks the user's credentials and returns a token if valid
func Authenticate(user User) (*TokenResponse, error) {
	// Here you would typically check the user credentials against a database
	if user.Username == "admin" && user.Password == "password" { // Replace with actual validation
		token, err := GenerateToken(user.Username)
		if err != nil {
			return nil, err
		}
		return &TokenResponse{Token: token}, nil
	}
	return nil, ErrInvalidCredentials
}

// Middleware to protect routes
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenString := r.Header.Get("Authorization")
		if tokenString == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		claims := &jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return secretKey, nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}