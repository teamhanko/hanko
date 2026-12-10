package tenant

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/gobuffalo/pop/v6"
	"github.com/gofrs/uuid"
	"github.com/spf13/cobra"
	"github.com/teamhanko/hanko/backend/v3/config"
	"github.com/teamhanko/hanko/backend/v3/persistence"
)

func NewConfigInitCommand() *cobra.Command {
	var (
		configFile string
		tenantID   string
	)

	cmd := &cobra.Command{
		Use:   "init",
		Short: "set a tenant's config from stdin, only if the tenant has no config yet",
		Long: `Reads a tenant config (JSON) from stdin, validates it the same way the management API does and
stores it as the config of the given tenant - but only if that tenant's config is still empty. A
tenant that already has a config is left unchanged, so this is safe to call after every deployment.

Requires multitenancy. Against a running deployment in a Kubernetes cluster, run it inside the
existing server pod, so it reuses the pod's already-mounted config and DB connectivity:

  kubectl exec -i -n <namespace> deploy/hanko -- /hanko tenant config init --config /etc/config/config.yaml --tenant_id <tenant_id> < tenant-config.json
`,
		Run: func(cmd *cobra.Command, args []string) {
			cfg, err := config.Load(&configFile)
			if err != nil {
				log.Fatal(err)
			}

			if !cfg.ApplicationConfig.MultiTenancy.Enabled {
				log.Fatal("tenant configs are only stored in the database if multitenancy is enabled")
			}

			if err = cfg.PostProcess(); err != nil {
				log.Fatalf("failed to post process config: %s", err)
			}

			tID, err := uuid.FromString(tenantID)
			if err != nil {
				log.Fatalf("invalid tenant_id: %s", err)
			}

			rawConfig, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				log.Fatalf("failed to read the tenant config from stdin: %s", err)
			}

			dbConnection, err := persistence.NewConnection(cfg.Database)
			if err != nil {
				log.Fatal(err)
			}
			persister := persistence.New(dbConnection)

			initialized, err := initTenantConfig(persister, cfg.ApplicationConfig, tID, rawConfig)
			if err != nil {
				log.Fatal(err)
			}

			if initialized {
				fmt.Printf("Initialized the config of tenant '%s'\n", tID.String())
			} else {
				fmt.Printf("Tenant '%s' already has a config, skipping\n", tID.String())
			}
		},
	}

	cmd.Flags().StringVar(&configFile, "config", "", "config file")
	cmd.Flags().StringVar(&tenantID, "tenant_id", "", "ID of the tenant whose config is initialized")
	_ = cmd.MarkFlagRequired("tenant_id")

	return cmd
}

// initTenantConfig stores rawConfig as the tenant's config if that config is still empty, after
// validating it. It returns false, without changing anything or validating rawConfig, if the tenant
// already has a config.
func initTenantConfig(persister persistence.Persister, appConfig config.ApplicationConfig, tenantID uuid.UUID, rawConfig []byte) (bool, error) {
	initialized := false
	err := persister.Transaction(func(tx *pop.Connection) error {
		tenantPersister := persister.GetTenantPersisterWithConnection(tx)

		tenant, err := tenantPersister.Get(tenantID)
		if err != nil {
			return fmt.Errorf("failed to get tenant: %w", err)
		}
		if tenant == nil {
			return fmt.Errorf("tenant with id '%s' not found", tenantID.String())
		}

		if !isEmptyTenantConfig(tenant.Config) {
			return nil
		}

		validatedConfig, err := validateTenantConfig(appConfig, rawConfig)
		if err != nil {
			return err
		}

		tenant.Config = validatedConfig
		if err = tenantPersister.Update(*tenant); err != nil {
			return fmt.Errorf("failed to update tenant: %w", err)
		}

		initialized = true
		return nil
	})

	return initialized, err
}

// validateTenantConfig parses and validates rawConfig the same way the management API does and
// returns the resulting config as JSON.
func validateTenantConfig(appConfig config.ApplicationConfig, rawConfig []byte) (json.RawMessage, error) {
	if len(bytes.TrimSpace(rawConfig)) == 0 {
		return nil, errors.New("the tenant config must not be empty")
	}

	tenantConfig, err := config.ParseMultitenancyTenantConfig(rawConfig)
	if err != nil {
		return nil, err
	}

	cfg := config.Config{
		ApplicationConfig: appConfig,
		TenantConfig:      *tenantConfig,
	}
	if err = cfg.ValidateTenantAndCrossConfig(); err != nil {
		return nil, fmt.Errorf("failed to validate tenant settings: %w", err)
	}

	validatedConfig, err := json.Marshal(tenantConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal the tenant config: %w", err)
	}

	return validatedConfig, nil
}

// isEmptyTenantConfig reports whether a stored tenant config is empty: no content or an empty JSON
// object. A config that can't be parsed doesn't count as empty, so it is never overwritten.
func isEmptyTenantConfig(rawConfig json.RawMessage) bool {
	if len(bytes.TrimSpace(rawConfig)) == 0 {
		return true
	}

	var fields map[string]any
	if err := json.Unmarshal(rawConfig, &fields); err != nil {
		return false
	}

	return len(fields) == 0
}
