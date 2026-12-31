package local_db

import (
	"testing"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/suite"
	"github.com/teamhanko/hanko/backend/v3/config"
	"github.com/teamhanko/hanko/backend/v3/test"
)

const (
	secretA = "secret-a-0123456789"
	secretB = "secret-b-0123456789"
	secretC = "secret-c-0123456789"
)

func TestSyncSecretKeysSuite(t *testing.T) {
	s := new(syncSecretKeysSuite)
	suite.Run(t, s)
}

type syncSecretKeysSuite struct {
	test.Suite
}

// sync runs SyncSecretKeys the way a server start does and returns the IDs of the persisted jwks.
func (s *syncSecretKeysSuite) sync(keys ...string) []int {
	cfg := config.DefaultConfig()
	cfg.SecretKeys = keys
	s.Require().NoError(SyncSecretKeys(cfg, s.Storage))

	jwks, err := s.Storage.GetJwkPersister().GetAll(uuid.FromStringOrNil(config.DefaultTenantID))
	s.Require().NoError(err)
	ids := make([]int, 0, len(jwks))
	for _, jwk := range jwks {
		ids = append(ids, jwk.ID)
	}
	return ids
}

func (s *syncSecretKeysSuite) signingKeyID(keys ...string) string {
	manager, err := NewDefaultManager(keys, s.Storage.GetJwkPersister())
	s.Require().NoError(err)
	key, err := manager.GetSigningKey(uuid.FromStringOrNil(config.DefaultTenantID))
	s.Require().NoError(err)
	return key.KeyID()
}

func (s *syncSecretKeysSuite) publicKeyCount(keys ...string) int {
	manager, err := NewDefaultManager(keys, s.Storage.GetJwkPersister())
	s.Require().NoError(err)
	publicKeys, err := manager.GetPublicKeys(uuid.FromStringOrNil(config.DefaultTenantID))
	s.Require().NoError(err)
	return publicKeys.Len()
}

func (s *syncSecretKeysSuite) deleteJwk(id int) {
	s.Require().NoError(s.Storage.GetConnection().RawQuery("DELETE FROM jwks WHERE id = ?", id).Exec())
}

func (s *syncSecretKeysSuite) TestRotation() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	s.ElementsMatch([]int{1}, s.sync(secretA))
	s.ElementsMatch([]int{1}, s.sync(secretA))
	oldKeyID := s.signingKeyID(secretA)

	// a new secret gets its own jwk, which becomes the signing key
	s.ElementsMatch([]int{1, 2}, s.sync(secretB, secretA))
	keyID := s.signingKeyID(secretB, secretA)
	s.NotEqual(oldKeyID, keyID)

	// the old secret is removed together with its jwk, restarts must not touch the remaining one
	s.deleteJwk(1)
	s.ElementsMatch([]int{2}, s.sync(secretB))
	s.ElementsMatch([]int{2}, s.sync(secretB))
	s.Equal(keyID, s.signingKeyID(secretB))

	// the next rotation still creates a jwk
	s.ElementsMatch([]int{2, 3}, s.sync(secretC, secretB))
	s.NotEqual(keyID, s.signingKeyID(secretC, secretB))
}

func (s *syncSecretKeysSuite) TestReplacedSecret() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	s.ElementsMatch([]int{1}, s.sync(secretA))

	// the only secret is replaced and its jwk deleted
	s.deleteJwk(1)
	s.ElementsMatch([]int{2}, s.sync(secretB))
	keyID := s.signingKeyID(secretB)

	s.ElementsMatch([]int{2}, s.sync(secretB))
	s.Equal(keyID, s.signingKeyID(secretB))
}

func (s *syncSecretKeysSuite) TestRemovedSecretKeepsJwks() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	s.ElementsMatch([]int{1}, s.sync(secretA))
	s.ElementsMatch([]int{1, 2}, s.sync(secretB, secretA))
	s.ElementsMatch([]int{1, 2}, s.sync(secretB))
}

func (s *syncSecretKeysSuite) TestWrongSecret() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	s.ElementsMatch([]int{1}, s.sync(secretA))
	keyID := s.signingKeyID(secretA)

	// a start with a wrong secret must not affect the instances with the right one
	s.ElementsMatch([]int{1}, s.sync(secretB))
	s.Equal(keyID, s.signingKeyID(secretA))
	s.Equal(1, s.publicKeyCount(secretA))
}

func (s *syncSecretKeysSuite) TestRotationWithMoreJwksThanSecrets() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	s.ElementsMatch([]int{1, 2, 3}, s.sync(secretA, secretB, secretC))
	s.ElementsMatch([]int{1, 2, 3}, s.sync(secretA))

	// the new secret gets a jwk of its own, which can be read without the old secret
	s.ElementsMatch([]int{1, 2, 3, 4}, s.sync(secretB, secretA))
	s.NotEmpty(s.signingKeyID(secretB))
	s.Equal(4, s.publicKeyCount(secretB, secretA))
	s.ElementsMatch([]int{1, 2, 3, 4}, s.sync(secretB, secretA))
}
