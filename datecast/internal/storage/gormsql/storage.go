
package gormsql

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type Storage struct {
	DB *gorm.DB
}

func New(dbTitle, dbUser, dbPassword, dbAddr, dbPort, dbName string) (*Storage, error) {
	const op = "gormsql.storage.New"

	dsn, err := buildDSN(dbTitle, dbUser, dbPassword, dbAddr, dbPort, dbName)
	if err != nil {
		return nil, err
	}

	var dialector gorm.Dialector
	switch dbTitle {
	case "postgres":
		dialector = postgres.Open(dsn)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:         "",
			SingularTable:       true,
			NoLowerCase:         false,
			IdentifierMaxLength: 64,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return &Storage{DB: db}, nil
}

func buildDSN(dbTitle, dbUser, dbPassword, dbAddr, dbPort, dbName string) (string, error) {
	addr := net.JoinHostPort(dbAddr, dbPort)

	switch dbTitle {
	case "postgres":
		u := &url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(dbUser, dbPassword),
			Host:   addr,
			Path:   "/" + dbName,
		}

		query := u.Query()
		query.Set("sslmode", "disable")
		u.RawQuery = query.Encode()

		return u.String(), nil
	default:
		return "", fmt.Errorf("unsupported database: %s", dbTitle)
	}
}

func (s *Storage) GetSQLDB() (*sql.DB, error) {
	const op = "gormsql.storage.GetSQLDB"

	SQLDB, err := s.DB.DB()

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return SQLDB, nil
}

func (s *Storage) Ping(ctx context.Context) error {
	db, err := s.GetSQLDB()
	if err != nil {
		return err
	}

	// A reachable database without the application schema is not ready.
	_, err = db.ExecContext(ctx, `SELECT u.id, u.created_at, u.updated_at, u.deleted_at,
		u.email, u.username, u.hashed_password, u.role,
		t.token_id, t.token, t.ip_address, t.created_at, t.expired_at, t.is_revoked
		FROM "user" u JOIN "refreshToken" t ON t.user_id = u.id LIMIT 0`)
	return err
}
