package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gofrs/uuid"
	"github.com/h2non/gock"
	"github.com/labstack/echo/v4"
	"github.com/teamhanko/hanko/backend/v3/config"
	"github.com/teamhanko/hanko/backend/v3/thirdparty"
	"github.com/teamhanko/hanko/backend/v3/utils"
)

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignUp_Google() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	gock.New(thirdparty.GoogleOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GoogleUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GoogleUser{
			ID:            "google_abcde",
			Email:         "test-google-signup@example.com",
			EmailVerified: true,
		})

	cfg := s.setUpConfig([]string{"google"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "google", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-google-signup@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("google", "google_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signup_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_Google() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.GoogleOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GoogleUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GoogleUser{
			ID:            "google_abcde",
			Email:         "test-with-google-identity@example.com",
			EmailVerified: true,
		})

	cfg := s.setUpConfig([]string{"google"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "google", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-google-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("google", "google_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), "", "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignUp_GitHub() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	gock.New(thirdparty.GithubOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GithubUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GithubUser{
			ID:   1234,
			Name: "John Doe",
		})

	gock.New(thirdparty.GitHubEmailsEndpoint).
		Get("/").
		Reply(200).
		JSON([]*thirdparty.GithubUserEmail{
			{
				Email:    "test-github-signup@example.com",
				Primary:  true,
				Verified: true,
			},
		})

	cfg := s.setUpConfig([]string{"github"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "github", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-github-signup@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("github", "1234")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signup_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_GitHub() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.GithubOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GithubUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GithubUser{
			ID:   1234,
			Name: "John Doe",
		})

	gock.New(thirdparty.GitHubEmailsEndpoint).
		Get("/").
		Reply(200).
		JSON([]*thirdparty.GithubUserEmail{
			{
				Email:    "test-with-github-identity@example.com",
				Primary:  true,
				Verified: true,
			},
		})

	cfg := s.setUpConfig([]string{"github"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "github", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-github-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("github", "1234")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignUp_Apple() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	fakeIdToken := s.setUpAppleIdToken("apple_abcde", "fakeClientID", "test-apple-signup@example.com", true, false)
	gock.New(thirdparty.AppleTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken", "id_token": fakeIdToken})

	fakeJwkSet := s.setUpFakeJwkSet()
	gock.New(thirdparty.AppleKeysEndpoint).
		Get("/").
		Reply(200).
		JSON(fakeJwkSet)

	cfg := s.setUpConfig([]string{"apple"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "apple", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-apple-signup@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("apple", "apple_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signup_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_Apple() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	fakeIdToken := s.setUpAppleIdToken("apple_abcde", "fakeClientID", "test-with-apple-identity@example.com", true, false)
	gock.New(thirdparty.AppleTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken", "id_token": fakeIdToken})

	fakeJwkSet := s.setUpFakeJwkSet()
	gock.New(thirdparty.AppleKeysEndpoint).
		Get("/").
		Reply(200).
		JSON(fakeJwkSet)

	cfg := s.setUpConfig([]string{"apple"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "apple", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-apple-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("apple", "apple_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_Apple_WithBooleanEmailVerifiedClaim() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	fakeIdToken := s.setUpAppleIdToken("apple_abcde", "fakeClientID", "test-with-apple-identity@example.com", true, true)
	gock.New(thirdparty.AppleTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken", "id_token": fakeIdToken})

	fakeJwkSet := s.setUpFakeJwkSet()
	gock.New(thirdparty.AppleKeysEndpoint).
		Get("/").
		Reply(200).
		JSON(fakeJwkSet)

	cfg := s.setUpConfig([]string{"apple"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "apple", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-apple-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("apple", "apple_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

// TestThirdPartyHandler_CallbackPost_UserParameter checks that the "user" form parameter is never
// forwarded in the redirect URL, and that only a valid Apple user value changes the state.
func (s *thirdPartySuite) TestThirdPartyHandler_CallbackPost_UserParameter() {
	tests := []struct {
		name                string
		provider            string
		rawUser             string
		expectStateModified bool
	}{
		{
			name:                "moves the name into the state for apple",
			provider:            "apple",
			rawUser:             `{"name":{"firstName":"Jane","lastName":"Doe"},"email":"jane@example.com"}`,
			expectStateModified: true,
		},
		{
			name:     "keeps the state unchanged for a provider other than apple",
			provider: "google",
			rawUser:  `{"name":{"firstName":"Jane","lastName":"Doe"},"email":"jane@example.com"}`,
		},
		{
			name:     "keeps the state unchanged for a malformed user value",
			provider: "apple",
			rawUser:  `{"name":`,
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			cfg := s.setUpConfig([]string{tt.provider}, []string{"https://example.com"})

			state, err := thirdparty.GenerateState(cfg, tt.provider, "https://example.com")
			s.Require().NoError(err)

			form := url.Values{"code": {"abcde"}, "state": {string(state)}, "user": {tt.rawUser}}
			req := httptest.NewRequest(http.MethodPost, "/thirdparty/callback", strings.NewReader(form.Encode()))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)

			c, rec := s.setUpContext(req, cfg.TenantConfig)
			handler := s.setUpHandler(cfg)

			s.Require().NoError(handler.CallbackPost(c))
			s.Equal(http.StatusSeeOther, rec.Code)

			location, err := url.Parse(rec.Header().Get("Location"))
			s.Require().NoError(err)

			s.False(location.Query().Has("user"))
			s.Equal("abcde", location.Query().Get("code"))

			forwardedState, err := thirdparty.DecodeState(cfg.ApplicationConfig, location.Query().Get("state"))
			s.Require().NoError(err)

			if tt.expectStateModified {
				s.Equal("Jane", forwardedState.GivenName)
				s.Equal("Doe", forwardedState.FamilyName)
			} else {
				s.Equal(string(state), location.Query().Get("state"))
			}
		})
	}
}

// TestThirdPartyHandler_Callback_SignUp_Apple_StoresNameFromUserParameter checks that the name
// Apple sends in the form POST ends up on the user created by the following callback.
func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignUp_Apple_StoresNameFromUserParameter() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	fakeIdToken := s.setUpAppleIdToken("apple_abcde", "fakeClientID", "test-apple-signup@example.com", true, false)
	gock.New(thirdparty.AppleTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken", "id_token": fakeIdToken})

	fakeJwkSet := s.setUpFakeJwkSet()
	gock.New(thirdparty.AppleKeysEndpoint).
		Get("/").
		Reply(200).
		JSON(fakeJwkSet)

	cfg := s.setUpConfig([]string{"apple"}, []string{"https://example.com"})
	handler := s.setUpHandler(cfg)

	state, err := thirdparty.GenerateState(cfg, "apple", "https://example.com")
	s.Require().NoError(err)

	form := url.Values{
		"code":  {"abcde"},
		"state": {string(state)},
		"user":  {`{"name":{"firstName":"Jane","lastName":"Doe"},"email":"test-apple-signup@example.com"}`},
	}
	postReq := httptest.NewRequest(http.MethodPost, "/thirdparty/callback", strings.NewReader(form.Encode()))
	postReq.Header.Set(echo.HeaderContentType, echo.MIMEApplicationForm)
	postCtx, postRec := s.setUpContext(postReq, cfg.TenantConfig)
	s.Require().NoError(handler.CallbackPost(postCtx))

	// The state cookie still holds the original state: the re-encrypted state keeps its nonce.
	getReq := httptest.NewRequest(http.MethodGet, postRec.Header().Get("Location"), nil)
	getReq.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})
	getCtx, getRec := s.setUpContext(getReq, cfg.TenantConfig)

	if s.NoError(handler.Callback(getCtx)) {
		s.Equal(http.StatusTemporaryRedirect, getRec.Code)
		s.assertLocationHeaderHasToken(getRec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-apple-signup@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.Require().NoError(err)
		s.Require().NotNil(email)

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.Require().NoError(err)
		s.Require().NotNil(user)

		s.Equal("Jane", user.GivenName.String)
		s.Equal("Doe", user.FamilyName.String)
		s.Equal("Jane Doe", user.Name.String)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignUp_Discord() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	gock.New(thirdparty.DiscordOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.DiscordUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.DiscordUser{
			ID:       "discord_abcde",
			Email:    "test-discord-signup@example.com",
			Verified: true,
		})

	cfg := s.setUpConfig([]string{"discord"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "discord", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-discord-signup@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("discord", "discord_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signup_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_Discord() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.DiscordOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.DiscordUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.DiscordUser{
			ID:       "discord_abcde",
			Email:    "test-with-discord-identity@example.com",
			Verified: true,
		})

	cfg := s.setUpConfig([]string{"discord"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "discord", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-discord-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("discord", "discord_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), "", "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignUp_Microsoft() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	fakeIdToken := s.setUpMicrosoftIdToken("microsoft_abcde", "fakeClientID", "test-microsoft-signup@example.com", true)
	gock.New(thirdparty.MicrosoftOAuthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken", "id_token": fakeIdToken})

	fakeJwkSet := s.setUpFakeJwkSet()
	gock.New(thirdparty.MicrosoftKeysEndpoint).
		Get("/").
		Reply(200).
		JSON(fakeJwkSet)

	cfg := s.setUpConfig([]string{"microsoft"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "microsoft", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-microsoft-signup@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("microsoft", "microsoft_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signup_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_Microsoft() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	fakeIdToken := s.setUpMicrosoftIdToken("microsoft_abcde", "fakeClientID", "test-with-microsoft-identity@example.com", true)
	gock.New(thirdparty.MicrosoftOAuthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken", "id_token": fakeIdToken})

	fakeJwkSet := s.setUpFakeJwkSet()
	gock.New(thirdparty.MicrosoftKeysEndpoint).
		Get("/").
		Reply(200).
		JSON(fakeJwkSet)

	cfg := s.setUpConfig([]string{"microsoft"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "microsoft", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-microsoft-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("microsoft", "microsoft_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), "", "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignUp_Facebook() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	gock.New(thirdparty.FacebookOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.FacebookUserInfoEndpoint).
		Get("/me").
		Reply(200).
		JSON(&thirdparty.FacebookUser{
			ID:    "facebook_abcde",
			Email: "test-facebook-signup@example.com",
		})

	cfg := s.setUpConfig([]string{"facebook"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "facebook", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-facebook-signup@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("facebook", "facebook_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signup_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_Facebook() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.FacebookOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.FacebookUserInfoEndpoint).
		Get("/me").
		Reply(200).
		JSON(&thirdparty.FacebookUser{
			ID:    "facebook_abcde",
			Email: "test-with-facebook-identity@example.com",
		})

	cfg := s.setUpConfig([]string{"facebook"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "facebook", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-facebook-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("facebook", "facebook_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), "", "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignUp_WithUnclaimedEmail() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.GoogleOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GoogleUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GoogleUser{
			ID:            "google_unclaimed_email",
			Email:         "unclaimed-email@example.com",
			EmailVerified: true,
		})

	cfg := s.setUpConfig([]string{"google"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "google", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("unclaimed-email@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.True(email.IsPrimary())

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("google", "google_unclaimed_email")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signup_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_ProviderEMailChangedToExistingEmail() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.GoogleOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GoogleUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GoogleUser{
			ID:            "google_abcde",
			Email:         "test-with-google-identity-changed@example.com",
			EmailVerified: true,
		})

	cfg := s.setUpConfig([]string{"google"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "google", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-google-identity-changed@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("google", "google_abcde")
		s.NotNil(identity)
		s.Equal("test-with-google-identity-changed@example.com", identity.Data["email"])

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), user.Emails.GetPrimary().Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_ProviderEMailChangedToUnclaimedEmail() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.GoogleOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GoogleUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GoogleUser{
			ID:            "google_abcde",
			Email:         "unclaimed-email@example.com",
			EmailVerified: true,
		})

	cfg := s.setUpConfig([]string{"google"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "google", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("unclaimed-email@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("google", "google_abcde")
		s.NotNil(identity)
		s.Equal("unclaimed-email@example.com", identity.Data["email"])

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), user.Emails.GetPrimary().Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_ProviderEMailChangedToNonExistentEmail() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.GoogleOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GoogleUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GoogleUser{
			ID:            "google_abcde",
			Email:         "non-existent-email@example.com",
			EmailVerified: true,
		})

	cfg := s.setUpConfig([]string{"google"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "google", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("non-existent-email@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)
		s.Len(user.Emails, 3)

		identity := email.Identities.GetIdentity("google", "google_abcde")
		s.NotNil(identity)
		s.Equal("non-existent-email@example.com", identity.Data["email"])

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), user.Emails.GetPrimary().Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_Link_ExistingAccountNoIdentities() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.GoogleOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GoogleUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GoogleUser{
			ID:            "google_1234",
			Email:         "test-no-identity@example.com",
			EmailVerified: true,
		})

	cfg := s.setUpConfig([]string{"google"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "google", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-no-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)
		s.Len(user.Emails, 1)

		identity := email.Identities.GetIdentity("google", "google_1234")
		s.NotNil(identity)
		s.Equal("test-no-identity@example.com", identity.Data["email"])

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_linking_succeeded"}, user.GetPublicID().String(), user.Emails.GetPrimary().Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_ConnectFromProfile_CustomProviderWithoutEmail() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New("https://eid.test.example").
		Post("/oauth2/token").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken", "token_type": "Bearer"})

	// Like eID brokers (e.g. Criipto), the provider does not send an email or email_verified claim at all.
	gock.New("https://eid.test.example").
		Get("/oauth2/userinfo").
		Reply(200).
		JSON(map[string]string{"sub": "eid_1234", "name": "Test User"})

	cfg := s.setUpConfig([]string{}, []string{"https://example.com"})
	s.True(cfg.Email.RequireVerification)
	cfg.ThirdParty.CustomProviders = config.CustomThirdPartyProviders{
		"eid": config.CustomThirdPartyProvider{
			ID:                    "custom_eid",
			DisplayName:           "eID",
			Enabled:               true,
			AllowLinking:          true,
			ClientID:              "fakeClientID",
			Secret:                "fakeClientSecret",
			Issuer:                "https://eid.test.example",
			AuthorizationEndpoint: "https://eid.test.example/oauth2/authorize",
			TokenEndpoint:         "https://eid.test.example/oauth2/token",
			UserinfoEndpoint:      "https://eid.test.example/oauth2/userinfo",
			Scopes:                []string{"openid"},
		},
	}

	// The logged-in user (test-no-identity@example.com) connects the provider from their profile.
	userID := uuid.FromStringOrNil("43fb7e88-4d5d-4b2b-9335-391e78d7e472")
	state, err := thirdparty.GenerateState(cfg, "custom_eid", "https://example.com", thirdparty.GenerateStateForFlowAPI(true), thirdparty.GenerateStateWithUserID(userID))
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	// The account comes from the session, not from an email match, so the missing email must not be rejected
	// as unverified.
	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		// The identity stays unlinked until the profile flow's ExchangeToken attaches it to the session user.
		identity, err := s.Storage.GetIdentityPersister().Get("eid_1234", "custom_eid", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.Require().NotNil(identity)
		s.Nil(identity.UserID)
		s.Nil(identity.EmailID)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_linking_succeeded"}, userID.String(), "", "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignUp_WithUnverifiedProviderEmail() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	gock.New(thirdparty.GoogleOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GoogleUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GoogleUser{
			ID:            "google_abcde",
			Email:         "test-google-signup@example.com",
			EmailVerified: false,
		})

	cfg := s.setUpConfig([]string{"google"}, []string{"https://example.com"})
	s.True(cfg.Email.RequireVerification)

	state, err := thirdparty.GenerateState(cfg, "google", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	// Signing up doesn't grant access to anyone else's account, so an unverified provider email is allowed
	// through here; ExchangeToken's downstream check (on the freshly-created, unverified Email row) is what
	// forces the user through email passcode confirmation before the flow can reach StateSuccess.
	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-google-signup@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.False(email.Verified)

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("google", "google_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signup_succeeded"}, user.GetPublicID().String(), email.Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_WithUnverifiedProviderEmail() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	fakeIdToken := s.setUpMicrosoftIdToken("microsoft_abcde", "fakeClientID", "test-with-microsoft-identity@example.com", false)
	gock.New(thirdparty.MicrosoftOAuthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken", "id_token": fakeIdToken})

	fakeJwkSet := s.setUpFakeJwkSet()
	gock.New(thirdparty.MicrosoftKeysEndpoint).
		Get("/").
		Reply(200).
		JSON(fakeJwkSet)

	cfg := s.setUpConfig([]string{"microsoft"}, []string{"https://example.com"})
	s.True(cfg.Email.RequireVerification)

	state, err := thirdparty.GenerateState(cfg, "microsoft", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	// This identity already exists and is signing back in with the same (still-unverified) email, not attaching
	// itself to a different account, so it isn't the account-takeover-by-linking scenario and is allowed through.
	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-microsoft-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.False(email.Verified)

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)

		identity := email.Identities.GetIdentity("microsoft", "microsoft_abcde")
		s.NotNil(identity)

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_signin_succeeded"}, user.GetPublicID().String(), "", "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_Link_GoogleToAccountWithGithubIdentity() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	gock.New(thirdparty.GoogleOauthTokenEndpoint).
		Post("/").
		Reply(200).
		JSON(map[string]string{"access_token": "fakeAccessToken"})

	gock.New(thirdparty.GoogleUserInfoEndpoint).
		Get("/").
		Reply(200).
		JSON(&thirdparty.GoogleUser{
			ID:            "google_1234",
			Email:         "test-with-github-identity@example.com",
			EmailVerified: true,
		})

	cfg := s.setUpConfig([]string{"google", "github"}, []string{"https://example.com"})

	state, err := thirdparty.GenerateState(cfg, "google", "https://example.com")
	s.NoError(err)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
	req.AddCookie(&http.Cookie{
		Name:  utils.HankoThirdpartyStateCookie,
		Value: string(state),
	})

	c, rec := s.setUpContext(req, cfg.TenantConfig)
	handler := s.setUpHandler(cfg)

	if s.NoError(handler.Callback(c)) {
		s.Equal(http.StatusTemporaryRedirect, rec.Code)

		s.assertLocationHeaderHasToken(rec)
		s.assertStateCookieRemoved(rec)

		email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-github-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(email)
		s.Len(email.Identities, 2)

		user, err := s.Storage.GetUserPersister().Get(*email.UserID, uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(err)
		s.NotNil(user)
		s.Len(user.Emails, 1)

		identity := email.Identities.GetIdentity("google", "google_1234")
		s.NotNil(identity)
		s.Equal("test-with-github-identity@example.com", identity.Data["email"])

		logs, lerr := s.Storage.GetAuditLogPersister().List(0, 0, nil, nil, []string{"thirdparty_linking_succeeded"}, user.GetPublicID().String(), user.Emails.GetPrimary().Address, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
		s.NoError(lerr)
		s.Len(logs, 1)
	}
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_Link_RetryProfileLinkWithPendingIdentity() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	cfg := s.setUpConfig([]string{"google", "github"}, []string{"https://example.com"})
	userID := uuid.FromStringOrNil("1d6a4824-d935-4980-8f18-8ee5d6efe2fc")

	// The first attempt leaves an identity that is not yet linked to the user, because the token is never exchanged.
	for i := 0; i < 2; i++ {
		gock.New(thirdparty.GoogleOauthTokenEndpoint).
			Post("/").
			Reply(200).
			JSON(map[string]string{"access_token": "fakeAccessToken"})

		gock.New(thirdparty.GoogleUserInfoEndpoint).
			Get("/").
			Reply(200).
			JSON(&thirdparty.GoogleUser{
				ID:            "google_1234",
				Email:         "test-with-github-identity@example.com",
				EmailVerified: true,
			})

		state, err := thirdparty.GenerateState(cfg, "google", "https://example.com", thirdparty.GenerateStateWithUserID(userID))
		s.NoError(err)

		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
		req.AddCookie(&http.Cookie{
			Name:  utils.HankoThirdpartyStateCookie,
			Value: string(state),
		})

		c, rec := s.setUpContext(req, cfg.TenantConfig)
		handler := s.setUpHandler(cfg)

		if s.NoError(handler.Callback(c)) {
			s.Equal(http.StatusTemporaryRedirect, rec.Code)
			s.assertLocationHeaderHasToken(rec)
			s.assertStateCookieRemoved(rec)
		}
	}

	identity, err := s.Storage.GetIdentityPersister().Get("google_1234", "google", uuid.FromStringOrNil(config.DefaultTenantID))
	s.NoError(err)
	s.NotNil(identity)
	s.Nil(identity.UserID)

	email, err := s.Storage.GetEmailPersister().FindByAddress("test-with-github-identity@example.com", uuid.FromStringOrNil(config.DefaultTenantID))
	s.NoError(err)
	s.NotNil(email)
	s.Len(email.Identities, 2)
}

func (s *thirdPartySuite) TestThirdPartyHandler_Callback_SignIn_WithPendingIdentity() {
	defer gock.Off()
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/thirdparty")
	s.NoError(err)

	cfg := s.setUpConfig([]string{"google", "github"}, []string{"https://example.com"})
	userID := uuid.FromStringOrNil("1d6a4824-d935-4980-8f18-8ee5d6efe2fc")

	// A profile link whose token is never exchanged, followed by a sign in with the same provider account.
	for _, stateOpts := range [][]func(*thirdparty.State){{thirdparty.GenerateStateWithUserID(userID)}, {}} {
		gock.New(thirdparty.GoogleOauthTokenEndpoint).
			Post("/").
			Reply(200).
			JSON(map[string]string{"access_token": "fakeAccessToken"})

		gock.New(thirdparty.GoogleUserInfoEndpoint).
			Get("/").
			Reply(200).
			JSON(&thirdparty.GoogleUser{
				ID:            "google_1234",
				Email:         "test-with-github-identity@example.com",
				EmailVerified: true,
			})

		state, err := thirdparty.GenerateState(cfg, "google", "https://example.com", stateOpts...)
		s.NoError(err)

		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/thirdparty/callback?code=abcde&state=%s", state), nil)
		req.AddCookie(&http.Cookie{
			Name:  utils.HankoThirdpartyStateCookie,
			Value: string(state),
		})

		c, rec := s.setUpContext(req, cfg.TenantConfig)
		handler := s.setUpHandler(cfg)

		if s.NoError(handler.Callback(c)) {
			s.Equal(http.StatusTemporaryRedirect, rec.Code)
			s.assertLocationHeaderHasToken(rec)
			s.assertStateCookieRemoved(rec)
		}
	}

	identity, err := s.Storage.GetIdentityPersister().Get("google_1234", "google", uuid.FromStringOrNil(config.DefaultTenantID))
	s.NoError(err)
	s.NotNil(identity)
	if s.NotNil(identity.UserID) {
		s.Equal(userID, *identity.UserID)
	}

	user, err := s.Storage.GetUserPersister().Get(userID, uuid.FromStringOrNil(config.DefaultTenantID))
	s.NoError(err)
	s.NotNil(user)
	s.Len(user.Identities, 2)
}
