package storage

import "github.com/just/securepaste/internal/models"

type PasteStore interface {
	Save(p *models.Paste) error
	Get(id string) (*models.Paste, error)
	Delete(id string) error
}
