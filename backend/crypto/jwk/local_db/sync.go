package local_db

import (
	"fmt"

	"github.com/gofrs/uuid"
	"github.com/teamhanko/hanko/backend/v3/config"
	"github.com/teamhanko/hanko/backend/v3/crypto/aes_gcm"
	"github.com/teamhanko/hanko/backend/v3/persistence"
	"github.com/teamhanko/hanko/backend/v3/persistence/models"
)

func SyncSecretKeys(cfg *config.Config, persister persistence.Storage) error {
	if !cfg.ApplicationConfig.MultiTenancy.Enabled && cfg.TenantConfig.Secrets.KeyManagement.Type == config.KEY_MANAGEMENT_STORE_LOCAL {
		tenantID := uuid.FromStringOrNil(config.DefaultTenantID)
		jwkPersister := persister.GetJwkPersister()
		jwkManager, err := NewDefaultManager(cfg.SecretKeys, jwkPersister)
		if err != nil {
			return fmt.Errorf("failed to create JWK manager: %w", err)
		}
		existing, err := jwkPersister.GetAll(tenantID)
		if err != nil {
			return fmt.Errorf("failed to retrieve JWKs: %w", err)
		}
		// There should be a jwk for every key. Compare their number, not the IDs:
		// the IDs have gaps once the jwk of a removed key has been deleted.
		missing := len(cfg.SecretKeys) - len(existing)
		if missing <= 0 {
			// there can be more jwks than keys, a newly added key needs a jwk nevertheless
			added, err := isFirstKeyAdded(cfg.SecretKeys, existing)
			if err != nil {
				return err
			}
			if added {
				missing = 1
			}
		}
		for i := 0; i < missing; i++ {
			_, err := jwkManager.GenerateKey(tenantID)
			if err != nil {
				return fmt.Errorf("failed to generate JWK: %w", err)
			}
		}
	}

	return nil
}

// isFirstKeyAdded reports whether the first key was added to the keys the jwks are encrypted with. It is false if a jwk
// can't be decrypted with any of the keys: the keys are misconfigured then, and a jwk encrypted with a wrong key would
// break the instances that use the right one.
func isFirstKeyAdded(keys []string, jwks []models.Jwk) (bool, error) {
	first, err := aes_gcm.NewAESGCM(keys[:1])
	if err != nil {
		return false, fmt.Errorf("failed to create encrypter: %w", err)
	}
	all, err := aes_gcm.NewAESGCM(keys)
	if err != nil {
		return false, fmt.Errorf("failed to create encrypter: %w", err)
	}
	for _, jwk := range jwks {
		if _, err := first.Decrypt(jwk.KeyData); err == nil {
			return false, nil
		}
		if _, err := all.Decrypt(jwk.KeyData); err != nil {
			return false, nil
		}
	}
	return true, nil
}
