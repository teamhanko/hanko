package thirdparty

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestParseAppleUser checks which first and last name ParseAppleUser returns for the "user" form
// parameter Apple sends.
func TestParseAppleUser(t *testing.T) {
	atLimit := strings.Repeat("ä", maxUserNameLength)
	tooLong := strings.Repeat("ä", maxUserNameLength+1)

	tests := []struct {
		name               string
		rawUser            string
		expectedGivenName  string
		expectedFamilyName string
		expectErr          bool
	}{
		{
			name:               "trims both names",
			rawUser:            `{"name":{"firstName":" Jane ","lastName":"Doe "},"email":"jane@example.com"}`,
			expectedGivenName:  "Jane",
			expectedFamilyName: "Doe",
		},
		{
			name:               "drops a name longer than the users table allows, keeps the other",
			rawUser:            `{"name":{"firstName":"` + tooLong + `","lastName":"Doe"}}`,
			expectedGivenName:  "",
			expectedFamilyName: "Doe",
		},
		{
			name:               "counts characters, not bytes, for the length limit",
			rawUser:            `{"name":{"firstName":"` + atLimit + `","lastName":"Doe"}}`,
			expectedGivenName:  atLimit,
			expectedFamilyName: "Doe",
		},
		{
			name:    "returns no names for a value with only an email",
			rawUser: `{"email":"jane@example.com"}`,
		},
		{
			name:      "returns an error for malformed JSON",
			rawUser:   `{"name":`,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			givenName, familyName, err := ParseAppleUser(tt.rawUser)

			if tt.expectErr {
				assert.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expectedGivenName, givenName)
			assert.Equal(t, tt.expectedFamilyName, familyName)
		})
	}
}

// TestApplyStateUserName checks which names ApplyStateUserName sets on the user data for the name
// carried in the state.
func TestApplyStateUserName(t *testing.T) {
	half := strings.Repeat("a", maxUserNameLength/2+1)

	tests := []struct {
		name               string
		state              State
		existingName       string
		expectedGivenName  string
		expectedFamilyName string
		expectedName       string
	}{
		{
			name:               "copies given and family name and joins them into the name",
			state:              State{GivenName: "Jane", FamilyName: "Doe"},
			expectedGivenName:  "Jane",
			expectedFamilyName: "Doe",
			expectedName:       "Jane Doe",
		},
		{
			name:              "joins without a trailing space when only a given name is present",
			state:             State{GivenName: "Jane"},
			expectedGivenName: "Jane",
			expectedName:      "Jane",
		},
		{
			name:               "leaves the name empty when the joined name exceeds the length limit",
			state:              State{GivenName: half, FamilyName: half},
			expectedGivenName:  half,
			expectedFamilyName: half,
			expectedName:       "",
		},
		{
			name:         "leaves the user data unchanged when the state carries no name",
			state:        State{},
			existingName: "Existing Name",
			expectedName: "Existing Name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userData := &UserData{Metadata: &Claims{Name: tt.existingName}}

			ApplyStateUserName(&tt.state, userData)

			assert.Equal(t, tt.expectedGivenName, userData.Metadata.GivenName)
			assert.Equal(t, tt.expectedFamilyName, userData.Metadata.FamilyName)
			assert.Equal(t, tt.expectedName, userData.Metadata.Name)
		})
	}
}
