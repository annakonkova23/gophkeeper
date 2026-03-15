package repository

import (
	"time"

	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

type StoreRepository interface {
	CreateUser(login, password string) error
	GetUserByLogin(loginSrc string) (string, string, error)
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
