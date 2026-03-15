package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

func (ds *DBStore) CreateUser(login, password string) error {

	_, err := ds.database.Exec(insertUser, login, password)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {
				return ErrorConflict
			}
		}
		return fmt.Errorf("failed to insert user: %w", err)
	}

	return nil
}

func (ds *DBStore) GetUserByLogin(loginSrc string) (string, string, error) {
	var login, password string

	err := ds.database.QueryRow(selectUserLogin, loginSrc).Scan(&login, &password)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", ErrorUserNotFound
		}
		return "", "", fmt.Errorf("database error: %w", err)
	}

	return login, password, nil
}
