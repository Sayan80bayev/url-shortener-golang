package repository

import (
	"database/sql"
	"fmt"
	"log"
	"url-shortener/internal/config"
	"url-shortener/internal/model"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type LinkRepository interface {
	Save(link model.Link) (model.Link, error)
	GetByShortCode(shortCode string) (model.Link, error)
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(cfg *config.Config) (*PostgresRepository, error) {
	psqlInfo := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)
	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS short_ads (
        advertisement_id UUID PRIMARY KEY,
        short_code TEXT UNIQUE NOT NULL
    );`)
	if err != nil {
		return nil, err
	}

	log.Println("Connected to PostgreSQL")
	return &PostgresRepository{db: db}, nil
}

// Save сохраняет ссылку и возвращает её с ID
func (r *PostgresRepository) Save(link model.Link) (model.Link, error) {
	if link.ID == "" {
		link.ID = uuid.New().String()
	}

	query := `
		INSERT INTO short_ads (advertisement_id, short_code)
		VALUES ($1, $2)
		ON CONFLICT (advertisement_id) DO UPDATE
		SET short_code = EXCLUDED.short_code
		RETURNING advertisement_id, short_code
	`

	var savedLink model.Link
	err := r.db.QueryRow(query, link.ID, link.ShortCode).Scan(&savedLink.ID, &savedLink.ShortCode)
	if err != nil {
		return model.Link{}, err
	}

	return savedLink, nil
}

func (r *PostgresRepository) GetByShortCode(shortCode string) (model.Link, error) {
	var link model.Link
	err := r.db.QueryRow(
		"SELECT advertisement_id, short_code FROM short_ads WHERE short_code = $1",
		shortCode,
	).Scan(&link.ID, &link.ShortCode)
	return link, err
}
