package thirdparty

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/teamhanko/hanko/backend/v3/config"
	"golang.org/x/oauth2"
)

func TestNewAnyOAuthProvider(t *testing.T) {
	_, err := NewAnyOAuthProvider(config.ThirdPartyProvider{Enabled: false}, "https://app.example/thirdparty/callback")
	assert.ErrorContains(t, err, "disabled")

	provider, err := NewAnyOAuthProvider(config.ThirdPartyProvider{
		ID:       "anyoauth",
		Enabled:  true,
		ClientID: "client-id",
		Secret:   "client-secret",
	}, "https://app.example/thirdparty/callback")
	require.NoError(t, err)
	assert.Equal(t, "anyoauth", provider.ID())
}

func TestAnyOAuthProviderAuthCodeURL(t *testing.T) {
	provider, err := NewAnyOAuthProvider(config.ThirdPartyProvider{
		ID:       "anyoauth",
		Enabled:  true,
		ClientID: "client-id",
		Secret:   "client-secret",
		Prompt:   "consent",
	}, "https://app.example/thirdparty/callback")
	require.NoError(t, err)

	verifier := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFG"
	authURL, err := url.Parse(provider.AuthCodeURL("state-value", oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("provider", "github")))
	require.NoError(t, err)

	assert.Equal(t, "https", authURL.Scheme)
	assert.Equal(t, "api.anyoauth.com", authURL.Host)
	assert.Equal(t, "/authorize", authURL.Path)

	query := authURL.Query()
	assert.Equal(t, "code", query.Get("response_type"))
	assert.Equal(t, "client-id", query.Get("client_id"))
	assert.Equal(t, "https://app.example/thirdparty/callback", query.Get("redirect_uri"))
	assert.Equal(t, "state-value", query.Get("state"))
	assert.Equal(t, "consent", query.Get("prompt"))
	assert.Equal(t, "github", query.Get("provider"))
	assert.Equal(t, "S256", query.Get("code_challenge_method"))
	assert.NotEmpty(t, query.Get("code_challenge"))
}

func TestAnyOAuthProviderGetUserData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/profile", r.URL.Path)
		assert.Equal(t, "Bearer access-token", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{
			"subject": "sub_123",
			"provider": "github",
			"providerSubject": "gh_456",
			"name": "Jane Doe",
			"username": "jane",
			"email": "jane@example.com",
			"emailVerified": true,
			"avatarUrl": "https://avatars.example/jane.png"
		}`))
		require.NoError(t, err)
	}))
	defer server.Close()

	provider, err := NewAnyOAuthProvider(config.ThirdPartyProvider{
		ID:       "anyoauth",
		Enabled:  true,
		ClientID: "client-id",
		Secret:   "client-secret",
	}, "https://app.example/thirdparty/callback")
	require.NoError(t, err)

	anyOAuthProvider := provider.(*anyOAuthProvider)
	anyOAuthProvider.userInfoEndpoint = server.URL + "/v1/profile"

	token := &oauth2.Token{
		AccessToken: "access-token",
		TokenType:   "Bearer",
		Expiry:      time.Now().Add(time.Hour),
	}
	data, err := provider.GetUserData(context.Background(), token)
	require.NoError(t, err)

	require.Len(t, data.Emails, 1)
	assert.Equal(t, "jane@example.com", data.Emails[0].Email)
	assert.True(t, data.Emails[0].Verified)
	assert.True(t, data.Emails[0].Primary)

	require.NotNil(t, data.Metadata)
	assert.Equal(t, AnyOAuthAPIBase, data.Metadata.Issuer)
	assert.Equal(t, "sub_123", data.Metadata.Subject)
	assert.Equal(t, "Jane Doe", data.Metadata.Name)
	assert.Equal(t, "jane", data.Metadata.PreferredUsername)
	assert.Equal(t, "https://avatars.example/jane.png", data.Metadata.Picture)
	assert.Equal(t, "jane@example.com", data.Metadata.Email)
	assert.True(t, data.Metadata.EmailVerified)
}

func TestAnyOAuthProviderGetUserDataUnverifiedEmail(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{
			"subject": "sub_123",
			"email": "jane@example.com",
			"emailVerified": false
		}`))
		require.NoError(t, err)
	}))
	defer server.Close()

	provider, err := NewAnyOAuthProvider(config.ThirdPartyProvider{
		ID:       "anyoauth",
		Enabled:  true,
		ClientID: "client-id",
		Secret:   "client-secret",
	}, "https://app.example/thirdparty/callback")
	require.NoError(t, err)

	provider.(*anyOAuthProvider).userInfoEndpoint = server.URL + "/v1/profile"
	token := &oauth2.Token{AccessToken: "access-token", TokenType: "Bearer", Expiry: time.Now().Add(time.Hour)}

	data, err := provider.GetUserData(context.Background(), token)
	require.NoError(t, err)
	require.Len(t, data.Emails, 1)
	assert.False(t, data.Emails[0].Verified)
	require.NotNil(t, data.Metadata)
	assert.False(t, data.Metadata.EmailVerified)
}

func TestAnyOAuthProviderGetUserDataInvalidProfile(t *testing.T) {
	tests := []struct {
		name     string
		response string
		status   int
		wantErr  string
	}{
		{
			name:     "missing subject",
			response: `{"email":"jane@example.com","emailVerified":true}`,
			wantErr:  "unable to find subject",
		},
		{
			name:     "missing email",
			response: `{"subject":"sub_123"}`,
			wantErr:  "unable to find email",
		},
		{
			name:     "http error",
			response: `{"error":"invalid token"}`,
			status:   http.StatusUnauthorized,
			wantErr:  "invalid token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if tt.status != 0 {
					w.WriteHeader(tt.status)
				}
				_, err := w.Write([]byte(tt.response))
				require.NoError(t, err)
			}))
			defer server.Close()

			provider, err := NewAnyOAuthProvider(config.ThirdPartyProvider{
				ID:       "anyoauth",
				Enabled:  true,
				ClientID: "client-id",
				Secret:   "client-secret",
			}, "https://app.example/thirdparty/callback")
			require.NoError(t, err)
			provider.(*anyOAuthProvider).userInfoEndpoint = server.URL + "/v1/profile"

			token := &oauth2.Token{AccessToken: "access-token", TokenType: "Bearer", Expiry: time.Now().Add(time.Hour)}
			data, err := provider.GetUserData(context.Background(), token)
			assert.Nil(t, data)
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestGetProviderAnyOAuth(t *testing.T) {
	provider, err := GetProvider(config.ThirdParty{
		RedirectURL: "https://app.example/thirdparty/callback",
		Providers: config.ThirdPartyProviders{
			AnyOAuth: config.ThirdPartyProvider{
				ID:       "anyoauth",
				Enabled:  true,
				ClientID: "client-id",
				Secret:   "client-secret",
			},
		},
	}, "anyoauth")
	require.NoError(t, err)
	assert.Equal(t, "anyoauth", provider.ID())
}
