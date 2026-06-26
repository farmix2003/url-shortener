package service

import (
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"time"

	"github.com/farmix2003/url-shortener/internal/repository"
)

type URLService struct {
	repo repository.URLRepository
}

func NewURLService(repo repository.URLRepository) *URLService {
	return &URLService{
		repo: repo,
	}
}

func generateShortCode(length int) string {

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

func (s *URLService) Create(ctx context.Context, originalUrl string) (string, error) {

	if err := validateURL(originalUrl); err != nil {
		return "", err
	}

	for i := 0; i < 5; i++ {

		code := generateShortCode(6)

		err := s.repo.Create(ctx, code, originalUrl)
		if err == nil {
			return code, nil
		}
	}

	return "", fmt.Errorf("failed to generate unique code")
}

func (s *URLService) Get(ctx context.Context, code string) (string, error) {
	return s.repo.Find(ctx, code)
}

func (s *URLService) IncrementClicks(ctx context.Context, code string) error {
	return s.repo.IncrementClicks(ctx, code)
}

func validateURL(rawURL string) error {
	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL format")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("URL must start with http or https")
	}

	if parsedURL.Host == "" {
		return fmt.Errorf("invalid URL host")
	}

	return nil
}
