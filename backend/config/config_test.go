package config

import (
	"os"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfigAccountParameters(t *testing.T) {
	cfg := DefaultConfig()
	assert.Equal(t, cfg.Account.AllowDeletion, false)
	assert.Equal(t, cfg.Account.AllowSignup, true)
}

func TestDefaultConfigSmtpParameters(t *testing.T) {
	cfg := DefaultConfig()
	assert.Equal(t, cfg.EmailDelivery.SMTP.Port, "465")
}

func TestParseValidConfig(t *testing.T) {
	configPath := "./config.yaml"
	cfg, err := Load(&configPath)
	if err != nil {
		t.Error(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}
}

func TestRootSmtpPasscodeSmtpConflict(t *testing.T) {
	configPath := "./root-passcode-smtp-config.yaml"
	_, err := Load(&configPath)
	assert.NoError(t, err)
}

func TestMinimalConfigValidates(t *testing.T) {
	configPath := "./minimal-config.yaml"
	cfg, err := Load(&configPath)
	if err != nil {
		t.Error(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}
}

func TestDefaultConfigHasNoSecretKeys(t *testing.T) {
	cfg := DefaultConfig()
	assert.Empty(t, cfg.SecretKeys)
	assert.Empty(t, cfg.Secrets.Keys)
}

func TestDeprecatedSecretKeysAreUsed(t *testing.T) {
	configPath := writeTestConfig(t, `
database:
  url: postgres://postgres:123456@127.0.0.1:5432/dummy
secrets:
  keys:
    - my-own-secret-key-1234
`)
	cfg, err := Load(&configPath)
	require.NoError(t, err)
	assert.Equal(t, []string{"my-own-secret-key-1234"}, cfg.SecretKeys)
}

func TestConfigWithoutSecretKeysFails(t *testing.T) {
	configPath := writeTestConfig(t, `
database:
  url: postgres://postgres:123456@127.0.0.1:5432/dummy
`)
	_, err := Load(&configPath)
	assert.ErrorContains(t, err, "at least one key must be defined")
}

func writeTestConfig(t *testing.T, content string) string {
	t.Helper()
	path := t.TempDir() + "/config.yaml"
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	return path
}

func TestRateLimiterConfig(t *testing.T) {
	configPath := "./minimal-config.yaml"
	cfg, err := Load(&configPath)

	if err != nil {
		t.Error(err)
	}
	cfg.RateLimiter.Enabled = true
	cfg.RateLimiter.Store = "in_memory"

	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}

	cfg.RateLimiter.Store = "redis"
	if err := cfg.Validate(); err == nil {
		t.Error("when specifying redis, the redis config should also be specified")
	}
	cfg.RateLimiter.Redis = &RedisConfig{
		Address:  "127.0.0.1:9876",
		Password: "password",
	}
	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}

	cfg.RateLimiter.Store = "notvalid"
	if err := cfg.Validate(); err == nil {
		t.Error("notvalid is not a valid backend")
	}
}

func TestFlowLockerConfig(t *testing.T) {
	configPath := "./minimal-config.yaml"
	cfg, err := Load(&configPath)

	if err != nil {
		t.Error(err)
	}
	cfg.FlowLocker.Enabled = true
	cfg.FlowLocker.Store = "in_memory"

	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}

	cfg.FlowLocker.Store = "redis"
	if err := cfg.Validate(); err == nil {
		t.Error("when specifying redis, the redis config should also be specified")
	}
	cfg.FlowLocker.Redis = &RedisConfig{
		Address:  "127.0.0.1:9876",
		Password: "password",
	}
	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}

	cfg.FlowLocker.Store = "notvalid"
	if err := cfg.Validate(); err == nil {
		t.Error("notvalid is not a valid backend")
	}
}

func TestEnvironmentVariables(t *testing.T) {
	err := os.Setenv("EMAIL_DELIVERY_SMTP_HOST", "valueFromEnvVars")
	require.NoError(t, err)

	err = os.Setenv("WEBAUTHN_RELYING_PARTY_ORIGINS", "https://hanko.io,https://auth.hanko.io")
	require.NoError(t, err)

	configPath := "./minimal-config.yaml"
	cfg, err := Load(&configPath)
	require.NoError(t, err)

	assert.Equal(t, "valueFromEnvVars", cfg.EmailDelivery.SMTP.Host)
	assert.True(t, reflect.DeepEqual([]string{"https://hanko.io", "https://auth.hanko.io"}, cfg.Webauthn.RelyingParty.Origins))
}

func TestParseSecurityNotificationsConfig(t *testing.T) {
	configPath := "./security-notifications-disabled-config.yaml"
	cfg, err := Load(&configPath)
	if err != nil {
		t.Error(err)
	}
	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}
	notificationsConfig := cfg.SecurityNotifications

	assert.False(t, notificationsConfig.Notifications.EmailCreate.Enabled)
	assert.False(t, notificationsConfig.Notifications.EmailDelete.Enabled)
	assert.False(t, notificationsConfig.Notifications.PrimaryEmailUpdate.Enabled)
	assert.False(t, notificationsConfig.Notifications.PasswordUpdate.Enabled)
	assert.False(t, notificationsConfig.Notifications.PasskeyCreate.Enabled)
	assert.False(t, notificationsConfig.Notifications.MFACreate.Enabled)
	assert.False(t, notificationsConfig.Notifications.MFADelete.Enabled)
}

func TestParseDefaultSecurityNotificationsConfig(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SecretKeys = []string{"abcdefghijklmnop"}
	if err := cfg.Validate(); err != nil {
		t.Error(err)
	}
	notificationsConfig := cfg.SecurityNotifications

	assert.True(t, notificationsConfig.Notifications.EmailCreate.Enabled)
	assert.True(t, notificationsConfig.Notifications.EmailDelete.Enabled)
	assert.True(t, notificationsConfig.Notifications.PrimaryEmailUpdate.Enabled)
	assert.True(t, notificationsConfig.Notifications.PasswordUpdate.Enabled)
	assert.True(t, notificationsConfig.Notifications.PasskeyCreate.Enabled)
	assert.True(t, notificationsConfig.Notifications.MFACreate.Enabled)
	assert.True(t, notificationsConfig.Notifications.MFADelete.Enabled)
}
