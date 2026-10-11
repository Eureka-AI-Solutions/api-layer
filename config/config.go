package config

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"time"

	"github.com/spf13/viper"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

func LoadConfig() {
	viper.SetConfigFile("config.yaml")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Println("No config.yaml file found")
	}
}

func GetDatabaseObject() (*bun.DB, error) {
	port := viper.GetString("DATABASE_PORT")
	if port == "" {
		return nil, errors.New("DATABASE_PORT is not set")
	}
	dbUser := viper.GetString("DATABASE_USER")
	dbPwd := viper.GetString("DATABASE_PASSWORD")
	dbHost := viper.GetString("DATABASE_HOST")
	dbName := viper.GetString("DATABASE_NAME")

	if dbUser == "" || dbPwd == "" || dbHost == "" || dbName == "" {
		return nil, errors.New("DATABASE CONFIGURATION IS NOT SET PROPERLY")
	}

	dsn := "postgres://" + dbUser + ":" + dbPwd + "@" + dbHost + ":" + port + "/" + dbName + "?sslmode=disable"

	connector := pgdriver.NewConnector(pgdriver.WithDSN(dsn))

	sqldb := sql.OpenDB(connector)
	if sqldb == nil {
		return nil, errors.New("failed to open database connection")
	}

	db := bun.NewDB(sqldb, pgdialect.New())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}

	return db, nil
}

func GetEnv() string {
	value := viper.GetString("APP_ENV")
	if value == "" {
		return "local"
	}

	return value
}

func FrontendURL() string {
	value := viper.GetString("FRONTEND_URL")
	if value == "" {
		return "http://localhost:5173"
	}

	return value
}
