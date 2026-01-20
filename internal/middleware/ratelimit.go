package middleware

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

var redis_client *redis.Client
var rate_limit_requests int
var rate_limit_window int

func Init_rate_limiter(host, port, password string, requests, window int) error {
	redis_client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       0,
	})

	rate_limit_requests = requests
	rate_limit_window = window

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redis_client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("failed to connect to Redis: %w", err)
	}

	log.Println("Redis connection established for rate limiting")
	return nil
}

func Rate_limit_middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var key string

		if user_id := r.Context().Value(User_id_key); user_id != nil {
			key = fmt.Sprintf("ratelimit:user:%s", user_id.(string))
		} else {
			key = fmt.Sprintf("ratelimit:ip:%s", get_client_ip(r))
		}

		ctx := context.Background()

		count, err := redis_client.Incr(ctx, key).Result()
		if err != nil {
			log.Printf("Redis error: %v", err)
			next.ServeHTTP(w, r)
			return
		}

		if count == 1 {
			redis_client.Expire(ctx, key, time.Duration(rate_limit_window)*time.Second)
		}

		if count > int64(rate_limit_requests) {
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rate_limit_requests))
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set("Retry-After", fmt.Sprintf("%d", rate_limit_window))
			http.Error(w, "Rate limit exceeded. Please try again later.", http.StatusTooManyRequests)
			return
		}

		remaining := rate_limit_requests - int(count)
		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rate_limit_requests))
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		next.ServeHTTP(w, r)
	}
}

func get_client_ip(r *http.Request) string {

	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return forwarded
	}

	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
