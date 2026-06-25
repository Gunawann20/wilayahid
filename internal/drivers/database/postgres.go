package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func postgresOpen(dsn string) gorm.Dialector {
	return postgres.Open(dsn)
}

func Connect(dsn string) (*gorm.DB, error) {
	return openDB(dsn)
}
