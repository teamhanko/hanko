package persistence

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/gobuffalo/pop/v6"
	"github.com/gofrs/uuid"
	"github.com/teamhanko/hanko/backend/v3/persistence/models"
)

type TokenPersister interface {
	Create(token models.Token) error
	GetByValue(value string, tenantID uuid.UUID) (*models.Token, error)
	Delete(token models.Token) error
}

type tokenPersister struct {
	db *pop.Connection
}

func NewTokenPersister(db *pop.Connection) TokenPersister {
	return &tokenPersister{db: db}
}

func (t tokenPersister) Create(token models.Token) error {
	vErr, err := t.db.ValidateAndCreate(&token)
	if err != nil {
		return err
	}

	if vErr != nil && vErr.HasAny() {
		return fmt.Errorf("token object validation failed: %w", vErr)
	}

	return nil
}

// GetByValue locks the token until the surrounding transaction ends, so it must be called inside one and returns
// an error otherwise.
func (t tokenPersister) GetByValue(value string, tenantID uuid.UUID) (*models.Token, error) {
	if t.db.TX == nil {
		return nil, errors.New("GetByValue must be called inside a transaction")
	}

	token := models.Token{}
	err := t.db.RawQuery("SELECT * FROM tokens WHERE value = ? AND tenant_id = ? FOR UPDATE", value, tenantID).First(&token)
	if err != nil && errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get token by value: %w", err)
	}

	return &token, nil
}

func (t tokenPersister) Delete(token models.Token) error {
	err := t.db.Destroy(&token)
	if err != nil {
		return fmt.Errorf("failed to delete token: %w", err)
	}

	return nil
}
