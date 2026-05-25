package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

var todoPassword = os.Getenv("TODO_PASSWORD")

func passHash(pass string) string {
	sum := sha256.Sum256([]byte(pass))
	return hex.EncodeToString(sum[:])
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if todoPassword == "" {
		writeError(w, "пароль не задан на сервере", http.StatusInternalServerError)
		return
	}
	if req.Password != todoPassword {
		writeError(w, "неверный пароль", http.StatusUnauthorized)
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"hash": passHash(todoPassword),
	})
	signed, err := token.SignedString([]byte(todoPassword))
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJson(w, map[string]string{"token": signed}, http.StatusOK)
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if todoPassword == "" {
			next(w, r)
			return
		}

		var raw string
		if cookie, err := r.Cookie("token"); err == nil {
			raw = cookie.Value
		}
		if raw == "" {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		tok, err := jwt.Parse(raw, func(t *jwt.Token) (interface{}, error) {
			return []byte(todoPassword), nil
		})
		if err != nil || !tok.Valid {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		claims, ok := tok.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}
		if claims["hash"] != passHash(todoPassword) {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
