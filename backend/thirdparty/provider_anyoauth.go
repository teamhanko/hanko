package thirdparty

import (
	"context"
	"errors"

	"github.com/teamhanko/hanko/backend/v3/config"
	"golang.org/x/oauth2"
)

const (
	AnyOAuthAPIBase          = "https://api.anyoauth.com"
	AnyOAuthAuthEndpoint     = AnyOAuthAPIBase + "/authorize"
	AnyOAuthTokenEndpoint    = AnyOAuthAPIBase + "/v1/token"
	AnyOAuthUserInfoEndpoint = AnyOAuthAPIBase + "/v1/profile"
)

type anyOAuthProvider struct {
	config           config.ThirdPartyProvider
	oauthConfig      *oauth2.Config
	userInfoEndpoint string
}

// AnyOAuthUser is the profile returned by AnyOAuth's /v1/profile endpoint.
type AnyOAuthUser struct {
	Subject         string `json:"subject"`
	Provider        string `json:"provider"`
	ProviderSubject string `json:"providerSubject"`
	Name            string `json:"name"`
	Username        string `json:"username"`
	Email           string `json:"email"`
	EmailVerified   bool   `json:"emailVerified"`
	AvatarURL       string `json:"avatarUrl"`
}

// NewAnyOAuthProvider creates an AnyOAuth third party provider. AnyOAuth is an
// OAuth 2.0 broker that signs in through the upstream provider configured as
// the default for the AnyOAuth project.
func NewAnyOAuthProvider(config config.ThirdPartyProvider, redirectURL string) (OAuthProvider, error) {
	if !config.Enabled {
		return nil, errors.New("anyoauth provider is disabled")
	}

	return &anyOAuthProvider{
		config: config,
		oauthConfig: &oauth2.Config{
			ClientID:     config.ClientID,
			ClientSecret: config.Secret,
			Endpoint: oauth2.Endpoint{
				AuthURL:  AnyOAuthAuthEndpoint,
				TokenURL: AnyOAuthTokenEndpoint,
			},
			RedirectURL: redirectURL,
		},
		userInfoEndpoint: AnyOAuthUserInfoEndpoint,
	}, nil
}

func (p anyOAuthProvider) AuthCodeURL(state string, opts ...oauth2.AuthCodeOption) string {
	if prompt := p.config.Prompt; prompt != "" {
		opts = append(opts, oauth2.SetAuthURLParam("prompt", prompt))
	}

	return p.oauthConfig.AuthCodeURL(state, opts...)
}

func (p anyOAuthProvider) GetOAuthToken(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return p.oauthConfig.Exchange(ctx, code, opts...)
}

func (p anyOAuthProvider) GetUserData(ctx context.Context, token *oauth2.Token) (*UserData, error) {
	var user AnyOAuthUser
	if err := makeRequest(ctx, token, p.oauthConfig, p.userInfoEndpoint, &user); err != nil {
		return nil, err
	}

	if user.Subject == "" {
		return nil, errors.New("unable to find subject with AnyOAuth provider")
	}

	if user.Email == "" {
		return nil, errors.New("unable to find email with AnyOAuth provider")
	}

	data := &UserData{
		Emails: []Email{
			{
				Email:    user.Email,
				Verified: user.EmailVerified,
				Primary:  true,
			},
		},
		Metadata: &Claims{
			Issuer:            AnyOAuthAPIBase,
			Subject:           user.Subject,
			Name:              user.Name,
			Picture:           user.AvatarURL,
			Email:             user.Email,
			EmailVerified:     user.EmailVerified,
			PreferredUsername: user.Username,
		},
	}

	return data, nil
}

func (p anyOAuthProvider) ID() string {
	return p.config.ID
}
