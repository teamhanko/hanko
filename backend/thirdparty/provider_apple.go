package thirdparty

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	zeroLogger "github.com/rs/zerolog/log"
	"github.com/teamhanko/hanko/backend/v3/config"
	"golang.org/x/oauth2"
)

const (
	AppleAPIBase       = "https://appleid.apple.com"
	AppleAuthEndpoint  = AppleAPIBase + "/auth/authorize"
	AppleTokenEndpoint = AppleAPIBase + "/auth/token"
	AppleKeysEndpoint  = AppleAPIBase + "/auth/keys"
)

var DefaultAppleScopes = []string{
	"name",
	"email",
}

type appleProvider struct {
	config      config.ThirdPartyProvider
	oauthConfig *oauth2.Config
}

func NewAppleProvider(config config.ThirdPartyProvider, redirectURL string) (OAuthProvider, error) {
	if !config.Enabled {
		return nil, errors.New("apple provider requested but disabled")
	}

	return &appleProvider{
		config: config,
		oauthConfig: &oauth2.Config{
			ClientID:     config.ClientID,
			ClientSecret: config.Secret,
			Endpoint: oauth2.Endpoint{
				AuthURL:  AppleAuthEndpoint,
				TokenURL: AppleTokenEndpoint,
			},
			RedirectURL: redirectURL,
			Scopes:      DefaultAppleScopes,
		},
	}, nil
}

func (a appleProvider) AuthCodeURL(state string, args ...oauth2.AuthCodeOption) string {
	opts := append(args, oauth2.SetAuthURLParam("response_mode", "form_post"))

	if prompt := a.config.Prompt; prompt != "" {
		opts = append(opts, oauth2.SetAuthURLParam("prompt", prompt))
	}

	authURL := a.oauthConfig.AuthCodeURL(state, opts...)
	u, _ := url.Parse(authURL)
	u.RawQuery = strings.ReplaceAll(u.RawQuery, "+", "%20")
	authURL = u.String()
	return authURL
}

func (a appleProvider) GetOAuthToken(ctx context.Context, code string, opts ...oauth2.AuthCodeOption) (*oauth2.Token, error) {
	return a.oauthConfig.Exchange(ctx, code, opts...)
}

func (a appleProvider) GetUserData(ctx context.Context, token *oauth2.Token) (*UserData, error) {
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, errors.New("id_token missing")
	}

	set, err := jwk.Fetch(ctx, AppleKeysEndpoint)
	if err != nil {
		return nil, err
	}

	parsedIDToken, err := jwt.Parse(
		[]byte(rawIDToken),
		jwt.WithKeySet(set),
		jwt.WithIssuer(AppleAPIBase),
		jwt.WithAudience(a.oauthConfig.ClientID),
	)

	if err != nil {
		return nil, err
	}

	email, ok := parsedIDToken.PrivateClaims()["email"].(string)
	if !ok {
		return nil, errors.New("email claim expected to be of type string")
	}

	var emailVerified = false
	emailVerifiedRaw, found := parsedIDToken.PrivateClaims()["email_verified"]
	if found {
		switch v := emailVerifiedRaw.(type) {
		case string:
			emailVerified, err = strconv.ParseBool(v)
			if err != nil {
				zeroLogger.Warn().Err(err).Msgf("could not parse 'email_verified' claim as bool")
			}
		case bool:
			emailVerified = v
		default:
			zeroLogger.Warn().Msgf("'email_verified' claim is neither of type 'string' or 'bool'")
		}
	}

	userData := &UserData{
		Emails: []Email{{
			Email:    email,
			Verified: emailVerified,
			Primary:  true,
		}},
		Metadata: &Claims{
			Issuer:        parsedIDToken.Issuer(),
			Subject:       parsedIDToken.Subject(),
			Email:         email,
			EmailVerified: emailVerified,
		},
	}

	return userData, nil
}

func (a appleProvider) ID() string {
	return a.config.ID
}

// maxUserNameLength is the length limit of the users table's name columns.
const maxUserNameLength = 255

// appleUser is the "user" form parameter Apple sends along with the authorization code, only on
// the first authorization of the app by a user. Its email is ignored - the email from the signed
// ID token is used instead.
type appleUser struct {
	Name struct {
		FirstName string `json:"firstName"`
		LastName  string `json:"lastName"`
	} `json:"name"`
}

// ParseAppleUser returns the trimmed first and last name from Apple's "user" form parameter. A
// name longer than the users table allows is returned empty.
func ParseAppleUser(rawUser string) (givenName string, familyName string, err error) {
	var user appleUser
	if err := json.Unmarshal([]byte(rawUser), &user); err != nil {
		return "", "", fmt.Errorf("could not parse apple user: %w", err)
	}

	return limitUserName(user.Name.FirstName), limitUserName(user.Name.LastName), nil
}

// ApplyStateUserName copies the given and family name carried in the state onto userData, and
// sets userData's name to both joined with a space.
//
// Apple sends the name only on the first authorization, so later sign-ins carry none: the user's
// name columns keep it (empty profile values never overwrite them), but the identity's stored data
// is replaced on every sign-in and therefore no longer contains it.
func ApplyStateUserName(state *State, userData *UserData) {
	if state.GivenName == "" && state.FamilyName == "" {
		return
	}

	userData.Metadata.GivenName = state.GivenName
	userData.Metadata.FamilyName = state.FamilyName
	userData.Metadata.Name = limitUserName(state.GivenName + " " + state.FamilyName)
}

func limitUserName(name string) string {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > maxUserNameLength {
		return ""
	}
	return name
}
