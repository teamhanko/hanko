package thirdparty

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gofrs/uuid"
	"github.com/teamhanko/hanko/backend/v3/config"
	"github.com/teamhanko/hanko/backend/v3/crypto"
	"github.com/teamhanko/hanko/backend/v3/crypto/aes_gcm"
)

func GenerateStateForFlowAPI(isFlow bool) func(*State) {
	return func(state *State) {
		state.IsFlow = isFlow
	}
}

func GenerateStateWithPKCECodeVerifier(codeVerifier string) func(state *State) {
	return func(state *State) {
		if codeVerifier != "" {
			state.CodeVerifier = codeVerifier
		}
	}
}

// GenerateStateWithUserID If the state is generated for a logged-in user, the OAuth request and response must only be used with the same already logged-in user.
func GenerateStateWithUserID(userID uuid.UUID) func(*State) {
	return func(state *State) {
		if userID != uuid.Nil {
			state.UserID = &userID
		}
	}
}

func GenerateState(config *config.Config, provider string, redirectTo string, options ...func(*State)) ([]byte, error) {
	if provider == "" {
		return nil, errors.New("provider must be present")
	}

	if redirectTo == "" {
		redirectTo = config.TenantConfig.ThirdParty.ErrorRedirectURL
	}

	nonce, err := crypto.GenerateRandomStringURLSafe(32)
	if err != nil {
		return nil, fmt.Errorf("could not generate nonce: %w", err)
	}

	now := time.Now().UTC()
	state := State{
		Provider:   provider,
		RedirectTo: redirectTo,
		IssuedAt:   now,
		ExpiresAt:  now.Add(time.Minute * 5),
		Nonce:      nonce,
	}

	for _, option := range options {
		option(&state)
	}

	encryptedState, err := EncodeState(config.ApplicationConfig, state)
	if err != nil {
		return nil, err
	}

	return []byte(encryptedState), nil
}

// EncodeState encrypts the state with the application's secret keys.
func EncodeState(config config.ApplicationConfig, state State) (string, error) {
	stateJson, err := json.Marshal(state)
	if err != nil {
		return "", fmt.Errorf("could not marshal state: %w", err)
	}

	aes, err := aes_gcm.NewAESGCM(config.SecretKeys)
	if err != nil {
		return "", fmt.Errorf("could not instantiate aesgcm: %w", err)
	}

	encryptedState, err := aes.Encrypt(stateJson)
	if err != nil {
		return "", fmt.Errorf("could not encrypt state: %w", err)
	}

	return encryptedState, nil
}

type State struct {
	Provider     string     `json:"provider"`
	RedirectTo   string     `json:"redirect_to"`
	IssuedAt     time.Time  `json:"issued_at"`
	ExpiresAt    time.Time  `json:"expires_at"`
	Nonce        string     `json:"nonce"`
	IsFlow       bool       `json:"is_flow"`
	CodeVerifier string     `json:"code_verifier,omitempty"`
	UserID       *uuid.UUID `json:"user_id,omitempty"`
	// GivenName and FamilyName are only set for the Apple provider: Apple sends the user's name
	// once, in the form POST to the callback, not in the ID token.
	GivenName  string `json:"given_name,omitempty"`
	FamilyName string `json:"family_name,omitempty"`
}

func VerifyState(config config.ApplicationConfig, state string, expectedState string) (*State, error) {
	decodedState, err := DecodeState(config, state)
	if err != nil {
		return nil, fmt.Errorf("could not decode state: %w", err)
	}

	if decodedState.CodeVerifier == "" {
		if expectedState == "" {
			return nil, errors.New("expected state must not be empty")
		}
		decodedExpectedState, err := DecodeState(config, expectedState)
		if err != nil {
			return nil, fmt.Errorf("could not decode expectedState: %w", err)
		}

		if decodedState.Nonce != decodedExpectedState.Nonce {
			return nil, errors.New("could not verify state")
		}
	}

	if time.Now().UTC().After(decodedState.ExpiresAt) {
		return nil, errors.New("state is expired")
	}

	return decodedState, nil
}

// DecodeState decrypts the state. It does not verify it - see VerifyState.
func DecodeState(config config.ApplicationConfig, state string) (*State, error) {
	aes, err := aes_gcm.NewAESGCM(config.SecretKeys)
	if err != nil {
		return nil, fmt.Errorf("could not instantiate aesgcm: %w", err)
	}

	decryptedState, err := aes.Decrypt(state)
	if err != nil {
		return nil, fmt.Errorf("could not decrypt state: %w", err)
	}

	var unmarshalledState State
	err = json.Unmarshal(decryptedState, &unmarshalledState)
	if err != nil {
		return nil, fmt.Errorf("could not unmarshal state: %w", err)
	}
	return &unmarshalledState, nil
}
