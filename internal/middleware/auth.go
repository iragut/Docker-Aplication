package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type Context_key string

const (
	User_id_key Context_key = "user_id"
	Email_key   Context_key = "email"
	Roles_key   Context_key = "roles"
)

type Claims struct {
	Sub          string `json:"sub"`
	Email        string `json:"email"`
	Realm_access struct {
		Roles []string `json:"roles"`
	} `json:"realm_access"`
	jwt.RegisteredClaims
}

var keycloak_url string
var keycloak_realm string

func Init_auth(url, realm string) {
	keycloak_url = url
	keycloak_realm = realm
}

func Auth_middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth_header := r.Header.Get("Authorization")
		if auth_header == "" {
			http.Error(w, "Missing authorization header", http.StatusUnauthorized)
			return
		}

		token_string := strings.TrimPrefix(auth_header, "Bearer ")
		if token_string == auth_header {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		claims, err := validate_token(token_string)
		if err != nil {
			log.Printf("Token validation error: %v", err)
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		if claims.Sub == "" {
			log.Printf("Token has empty sub claim")
			http.Error(w, "Invalid token: missing user ID", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), User_id_key, claims.Sub)
		ctx = context.WithValue(ctx, Email_key, claims.Email)
		ctx = context.WithValue(ctx, Roles_key, claims.Realm_access.Roles)

		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func validate_token(token_string string) (*Claims, error) {
	token, _, err := new(jwt.Parser).ParseUnverified(token_string, &Claims{})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(*Claims); ok {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token claims")
}

func Require_role(role string, next http.HandlerFunc) http.HandlerFunc {
	return Auth_middleware(func(w http.ResponseWriter, r *http.Request) {
		roles := r.Context().Value(Roles_key).([]string)

		has_role := false
		for _, r := range roles {
			if r == role {
				has_role = true
				break
			}
		}

		if !has_role {
			http.Error(w, "Insufficient permissions", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
