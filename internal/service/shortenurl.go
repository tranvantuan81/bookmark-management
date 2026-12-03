package service

import (
	"context"
	"crypto/rand"
	"math/big"

	"github.com/tranvantuan81/bookmark-management/internal/repository"
)

const (
	charset           = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	defaultCodeLength = 7
)

// ShortenURL defines the interface for the shorten URL service.
//
//go:generate mockery --name=ShortenURL --filename shortenurl.go --outpkg service_mocks
type ShortenURL interface {
	CreateShortenLink(ctx context.Context, url string, expTime int64) (string, error)
}

type shortenURL struct {
	r       repository.URLStorage
	codeGen func(length int) (string, error)
}

// NewShortenURL creates a new instance of the ShortenURL service.
func NewShortenURL(r repository.URLStorage) ShortenURL {
	return &shortenURL{
		r:       r,
		codeGen: genCode,
	}
}

// CreateShortenLink generates a shortened link for the given URL and stores it in the repository.
func (s *shortenURL) CreateShortenLink(ctx context.Context, url string, expTime int64) (string, error) {
	// generate code
	code, err := s.codeGen(defaultCodeLength)
	if err != nil {
		return "", err
	}
	// storage url theo code
	err = s.r.StoreURL(ctx, code, url, expTime)
	if err != nil {
		return "", err
	}
	// return code
	return code, nil
}

// genCode generates a random code of the specified length using the defined charset.
func genCode(length int) (string, error) {
	code := make([]byte, length)
	for i := range length {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		code[i] = charset[n.Int64()]
	}
	return string(code), nil
}
