CREATE INDEX IF NOT EXISTS "emails_user_id_idx" ON "emails" (user_id);
CREATE INDEX IF NOT EXISTS "identities_user_id_idx" ON "identities" (user_id);
CREATE INDEX IF NOT EXISTS "identities_email_id_idx" ON "identities" (email_id);
CREATE INDEX IF NOT EXISTS "webauthn_credentials_user_id_idx" ON "webauthn_credentials" (user_id);
CREATE INDEX IF NOT EXISTS "webauthn_credential_transports_webauthn_credential_id_idx" ON "webauthn_credential_transports" (webauthn_credential_id);
CREATE INDEX IF NOT EXISTS "user_custom_claims_user_id_idx" ON "user_custom_claims" (user_id);
