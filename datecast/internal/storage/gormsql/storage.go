package gormsql

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"time"

	msql "gorm.io/driver/mysql"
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
	case "mysql":
		dialector = msql.Open(dsn)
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

	err = CreateDB(db)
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
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dbUser, dbPassword, dbAddr, dbPort, dbName), nil
	default:
		return "", fmt.Errorf("unsupported database: %s", dbTitle)
	}
}

func CreateDB(db *gorm.DB) error {
	const op = "gormsql.storage.CreateDB"

	err := db.AutoMigrate(User{}, RefreshToken{})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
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
	return db.PingContext(ctx)
}
