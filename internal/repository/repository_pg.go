package repository

import (
	"database/sql"
	"fmt"
	"log"
	"url-shortener/internal/config"
	"url-shortener/internal/model"

	_ "github.com/lib/pq"
)

type AdRepository interface {
	Save(ad model.Advertisement) error
	GetByShortCode(shortCode string) (model.Advertisement, error)
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(cfg *config.Config) (*PostgresRepository, error) {
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS short_ads (
        id SERIAL PRIMARY KEY,
        advertisement_id UUID UNIQUE NOT NULL,
        short_code TEXT UNIQUE NOT NULL
    );`)
	if err != nil {
		return nil, err
	}

	log.Println("Connected to PostgreSQL")
	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) Save(ad model.Advertisement) error {
	_, err := r.db.Exec("INSERT INTO short_ads (advertisement_id, short_code) VALUES ($1, $2) ON CONFLICT DO NOTHING",
		ad.ID, ad.ShortCode)
	return err
}

func (r *PostgresRepository) GetByShortCode(shortCode string) (model.Advertisement, error) {
	var ad model.Advertisement
	err := r.db.QueryRow("SELECT advertisement_id, short_code FROM short_ads WHERE short_code = $1", shortCode).
		Scan(&ad.ID, &ad.ShortCode)
	return ad, err
}
