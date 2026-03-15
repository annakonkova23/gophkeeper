package repository

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/konkovaanna23/gophkeeper/internal/model"
	"go.uber.org/zap"
)

type StoreRepository interface {
	CreateUser(ctx context.Context, login, password string) error
	GetUserByLogin(ctx context.Context, loginSrc string) (string, string, error)
	SaveAuthData(ctx context.Context, user string, auth model.AuthData) error
	SaveFileChunk(ctx context.Context, user, file model.FileChunk) error
	SaveTextData(ctx context.Context, user, text model.TextData) error
	SaveBankCardData(ctx context.Context, user string, bankCard model.BankCardData) error
	GetAuthData(ctx context.Context, user, site string) (*model.AuthData, error)
	GetFileChunk(ctx context.Context, user, fileName string, chunkNum int) (*model.FileChunk, error)
	GetTextData(ctx context.Context, user, title string) (*model.TextData, error)
	GetBankCardData(ctx context.Context, user, encryptedNumber string) (*model.BankCardData, error)
}

type DBStore struct {
	database        *sqlx.DB
	timeoutInterval time.Duration
	logger          *zap.Logger
}

func NewDBStore(logger *zap.Logger, db *sqlx.DB, timeout time.Duration) *DBStore {
	return &DBStore{
		database:        db,
		timeoutInterval: timeout,
		logger:          logger,
	}
}
