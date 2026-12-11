package persistence_test

import (
	"testing"
	"time"

	"github.com/gobuffalo/pop/v6"
	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/suite"
	"github.com/teamhanko/hanko/backend/v3/config"
	"github.com/teamhanko/hanko/backend/v3/test"
)

const tokenFixtureValue = "Trkauhl3q7XVxw5JcDH80lTe1KxzydIw0OcizH7umWk="

func TestTokenPersisterSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(tokenPersisterSuite))
}

type tokenPersisterSuite struct {
	test.Suite
}

// GetByValue makes a second reader of the same token wait until the first reader's transaction ends.
func (s *tokenPersisterSuite) TestGetByValue_LocksUntilTransactionEnds() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	s.Require().NoError(s.LoadFixtures("../test/fixtures/token"))

	tenantID := uuid.FromStringOrNil(config.DefaultTenantID)

	type readResult struct {
		found bool
		err   error
	}

	secondRead := make(chan readResult, 1)
	secondReadReturnedEarly := false

	err := s.Storage.Transaction(func(tx *pop.Connection) error {
		tokenPersister := s.Storage.GetTokenPersisterWithConnection(tx)

		lockedToken, err := tokenPersister.GetByValue(tokenFixtureValue, tenantID)
		if err != nil {
			return err
		}
		s.Require().NotNil(lockedToken)

		go func() {
			var result readResult
			result.err = s.Storage.Transaction(func(tx *pop.Connection) error {
				token, err := s.Storage.GetTokenPersisterWithConnection(tx).GetByValue(tokenFixtureValue, tenantID)
				result.found = token != nil
				return err
			})
			secondRead <- result
		}()

		select {
		case <-secondRead:
			secondReadReturnedEarly = true
		case <-time.After(500 * time.Millisecond):
		}

		return tokenPersister.Delete(*lockedToken)
	})
	s.Require().NoError(err)
	s.Require().False(secondReadReturnedEarly, "the second read did not wait for the first transaction to end")

	// The first transaction deleted the token, so the second read finds nothing once it is released.
	result := <-secondRead
	s.Require().NoError(result.err)
	s.Require().False(result.found)
}

// GetByValue refuses to run outside a transaction.
func (s *tokenPersisterSuite) TestGetByValue_RequiresTransaction() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	_, err := s.Storage.GetTokenPersister().GetByValue(tokenFixtureValue, uuid.FromStringOrNil(config.DefaultTenantID))
	s.Require().ErrorContains(err, "must be called inside a transaction")
}
