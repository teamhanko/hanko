package tenant

import (
	"encoding/json"
	"testing"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/suite"
	"github.com/teamhanko/hanko/backend/v3/test"
)

const (
	emptyConfigTenantID    = "00000000-0000-0000-0000-000000000001"
	existingConfigTenantID = "6a3f1f6e-2b1c-4b8e-9a4d-6f0d2c7e8b91"
)

func TestConfigInitSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(configInitSuite))
}

type configInitSuite struct {
	test.Suite
}

// TestInitTenantConfig checks when initTenantConfig stores the given config as the tenant's config
// and when it leaves the stored config unchanged.
func (s *configInitSuite) TestInitTenantConfig() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	tests := []struct {
		name                string
		tenantID            string
		rawConfig           string
		expectErr           bool
		expectInitialized   bool
		expectedServiceName string
	}{
		{
			name:                "stores the config of a tenant whose config is empty",
			tenantID:            emptyConfigTenantID,
			rawConfig:           `{"service":{"name":"Test Service"}}`,
			expectInitialized:   true,
			expectedServiceName: "Test Service",
		},
		{
			name:                "leaves an existing config unchanged",
			tenantID:            existingConfigTenantID,
			rawConfig:           `{"service":{"name":"Test Service"}}`,
			expectedServiceName: "Existing Service",
		},
		{
			name:                "skips an existing config without validating the input",
			tenantID:            existingConfigTenantID,
			rawConfig:           `{"service":`,
			expectedServiceName: "Existing Service",
		},
		{
			name:      "rejects a config that is not valid JSON and leaves the empty config unchanged",
			tenantID:  emptyConfigTenantID,
			rawConfig: `{"service":`,
			expectErr: true,
		},
		{
			name:      "rejects an empty input",
			tenantID:  emptyConfigTenantID,
			rawConfig: " \n",
			expectErr: true,
		},
		{
			name:      "fails for an unknown tenant",
			tenantID:  "f6c0c6a1-4a5e-4b1f-8c63-1d2e3f405162",
			rawConfig: `{"service":{"name":"Test Service"}}`,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			s.Require().NoError(s.LoadFixtures("../../test/fixtures/tenant_config_init"))

			tenantID := uuid.FromStringOrNil(tt.tenantID)
			initialized, err := initTenantConfig(s.Storage, test.DefaultConfig.ApplicationConfig, tenantID, []byte(tt.rawConfig))

			if tt.expectErr {
				s.Error(err)
			} else {
				s.Require().NoError(err)
			}
			s.Equal(tt.expectInitialized, initialized)

			tenant, err := s.Storage.GetTenantPersister().Get(tenantID)
			s.Require().NoError(err)
			if tenant == nil {
				return
			}

			var stored struct {
				Service struct {
					Name string `json:"name"`
				} `json:"service"`
			}
			s.Require().NoError(json.Unmarshal(tenant.Config, &stored))
			s.Equal(tt.expectedServiceName, stored.Service.Name)
		})
	}
}
