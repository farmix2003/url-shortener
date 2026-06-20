package service

import (
	"context"
	"math/rand"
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
	code := generateShortCode(6)
	err := s.repo.Create(ctx, code, originalUrl)
	if err != nil {
		return "", err
	}
	return code, nil
}

func (s *URLService) Get(ctx context.Context, code string) (string, error) {
	return s.repo.Find(ctx, code)
}
