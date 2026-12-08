package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"

	"github.com/tranvantuan81/bookmark-management/internal/repository"
)

const (
	charset           = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	defaultCodeLength = 7
	maxGenCodeRetries = 5
)

// ErrGenerateUniqueCode is returned when no unused code is found within the retry limit.
var ErrGenerateUniqueCode = errors.New("cannot generate a unique code")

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
	// generate code, retry until it is not used yet
	code, err := s.genUniqueCode(ctx)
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

// genUniqueCode generates a code that does not exist in the repository, retrying up to maxGenCodeRetries times.
func (s *shortenURL) genUniqueCode(ctx context.Context) (string, error) {
	for range maxGenCodeRetries {
		code, err := s.codeGen(defaultCodeLength)
		if err != nil {
			return "", err
		}

		exists, err := s.r.Exists(ctx, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}

	return "", ErrGenerateUniqueCode
}
