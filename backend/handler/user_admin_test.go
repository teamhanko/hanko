package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/stretchr/testify/suite"
	"github.com/teamhanko/hanko/backend/v3/config"
	"github.com/teamhanko/hanko/backend/v3/dto/admin"
	"github.com/teamhanko/hanko/backend/v3/persistence/models"
	"github.com/teamhanko/hanko/backend/v3/test"
)

func TestUserHandlerAdminSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(userAdminSuite))
}

type userAdminSuite struct {
	test.Suite
}

func (s *userAdminSuite) TestUserHandlerAdmin_Delete() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	err := s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	cfg := test.DefaultConfig
	err = cfg.PostProcess()
	s.Require().NoError(err)
	e := NewAdminRouter(&cfg, s.Storage, nil)

	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/users/%s", "38bf5a00-d7ea-40a5-a5de-48722c148925"), nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	s.Equal(http.StatusNoContent, rec.Code)

	count, err := s.Storage.GetUserPersister().Count([]uuid.UUID{}, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
	s.Require().NoError(err)
	s.Equal(3, count)
}

func (s *userAdminSuite) TestUserHandlerAdmin_Delete_UnknownUserId() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	err := s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	cfg := test.DefaultConfig
	err = cfg.PostProcess()
	s.Require().NoError(err)
	e := NewAdminRouter(&cfg, s.Storage, nil)

	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/users/%s", "1e5dcc5c-8570-43cb-ba8b-caa88bbfc7ac"), nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	s.Equal(http.StatusNotFound, rec.Code)

	count, err := s.Storage.GetUserPersister().Count([]uuid.UUID{}, "", "", uuid.FromStringOrNil(config.DefaultTenantID))
	s.Require().NoError(err)
	s.Equal(4, count)
}

func (s *userAdminSuite) TestUserHandlerAdmin_Delete_InvalidUserId() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	cfg := test.DefaultConfig
	err := cfg.PostProcess()
	s.Require().NoError(err)
	e := NewAdminRouter(&cfg, s.Storage, nil)

	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/users/%s", "invalidId"), nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	s.Equal(http.StatusBadRequest, rec.Code)
}

// TestUserHandlerAdmin_Get_UsesPublicIdNotInternalId proves :id in the URL resolves via
// public_id, and the real internal id no longer works as a lookup key at all.
func (s *userAdminSuite) TestUserHandlerAdmin_Get_UsesPublicIdNotInternalId() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	err := s.LoadFixtures("../test/fixtures/user_admin_public_id")
	s.Require().NoError(err)

	e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)

	internalID := "3c1c8f0a-1111-4a11-8a11-111111111111"
	publicID := "4d2d9f1b-2222-4b22-8b22-222222222222"

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%s", internalID), nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	s.Equal(http.StatusNotFound, rec.Code, "the real internal id must not resolve a user")

	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/users/%s", publicID), nil)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	s.Equal(http.StatusOK, rec.Code, "the public_id must resolve the user")

	var user admin.User
	err = json.Unmarshal(rec.Body.Bytes(), &user)
	s.Require().NoError(err)
	s.Equal(publicID, user.ID.String(), "the returned \"id\" must be the public_id, never the internal id")
}

// TestUserHandlerAdmin_Create_SamePublicIdAcrossTenants exercises the full HTTP path
// (/:tenant_id/users/:id) with multi-tenancy actually enabled, rather than a single-tenant
// router or a direct persister call. Proves the motivating scenario end-to-end: two different
// tenants can create a user with the same caller-supplied id without collision, each GET
// resolves only within its own tenant, and the same id in a third tenant's URL 404s.
func (s *userAdminSuite) TestUserHandlerAdmin_Create_SamePublicIdAcrossTenants() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	tenantAID, err := uuid.NewV4()
	s.Require().NoError(err)
	tenantBID, err := uuid.NewV4()
	s.Require().NoError(err)

	now := time.Now()
	tenantPersister := s.Storage.GetTenantPersister()
	s.Require().NoError(tenantPersister.Create(models.Tenant{ID: tenantAID, Config: json.RawMessage("{}"), CreatedAt: now, UpdatedAt: now}))
	s.Require().NoError(tenantPersister.Create(models.Tenant{ID: tenantBID, Config: json.RawMessage("{}"), CreatedAt: now, UpdatedAt: now}))

	cfg := test.DefaultConfig
	cfg.MultiTenancy.Enabled = true
	s.Require().NoError(cfg.PostProcess())

	e := NewAdminRouter(&cfg, s.Storage, nil)

	sharedID := "98a46ea2-51f6-4e30-bd29-8272de77c8c8"
	body := fmt.Sprintf(`{"id": "%s", "emails": [{"address": "test@test.com", "is_primary": true}]}`, sharedID)

	// Same caller-supplied id, two different tenants: both creates must succeed.
	for _, tenantID := range []uuid.UUID{tenantAID, tenantBID} {
		req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/%s/users", tenantID), strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		s.Require().Equal(http.StatusOK, rec.Code, "tenant %s: create with id %s must succeed", tenantID, sharedID)
	}

	// Each tenant's GET must resolve to its own user, both showing the same public id back.
	for _, tenantID := range []uuid.UUID{tenantAID, tenantBID} {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/%s/users/%s", tenantID, sharedID), nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		s.Require().Equal(http.StatusOK, rec.Code, "tenant %s: get by public id must succeed", tenantID)

		var user admin.User
		s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &user))
		s.Equal(sharedID, user.ID.String())
	}

	// A third, unrelated tenant must not see either user under this id.
	tenantCID, err := uuid.NewV4()
	s.Require().NoError(err)
	s.Require().NoError(tenantPersister.Create(models.Tenant{ID: tenantCID, Config: json.RawMessage("{}"), CreatedAt: now, UpdatedAt: now}))

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/%s/users/%s", tenantCID, sharedID), nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	s.Equal(http.StatusNotFound, rec.Code, "an unrelated tenant must not resolve another tenant's user")
}

func (s *userAdminSuite) TestUserHandlerAdmin_List() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	err := s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	s.Equal(http.StatusOK, rec.Code)
	s.Equal("4", rec.Header().Get("X-Total-Count"))
	s.Equal("<http://example.com/users?page=1&per_page=20>; rel=\"first\"", rec.Header().Get("Link"))
}

func (s *userAdminSuite) TestUserHandlerAdmin_List_Pagination() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	err := s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)

	req := httptest.NewRequest(http.MethodGet, "/users?page=1&per_page=1", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if s.Equal(http.StatusOK, rec.Code) {
		s.Equal("4", rec.Header().Get("X-Total-Count"))

		var got []models.User
		err = json.Unmarshal(rec.Body.Bytes(), &got)
		s.Require().NoError(err)

		s.Equal(1, len(got))
		s.Equal("<http://example.com/users?page=4&per_page=1>; rel=\"last\",<http://example.com/users?page=2&per_page=1>; rel=\"next\"", rec.Header().Get("Link"))
	}
}

// TestUserHandlerAdmin_List_Pagination_BehindProxy tests that the Link header uses https when a proxy with a public
// address sends X-Forwarded-Proto: https.
func (s *userAdminSuite) TestUserHandlerAdmin_List_Pagination_BehindProxy() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	err := s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.RemoteAddr = "35.191.1.2:12345"
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	s.Require().Equal(http.StatusOK, rec.Code)
	s.Equal("<https://example.com/users?page=1&per_page=20>; rel=\"first\"", rec.Header().Get("Link"))
}

func (s *userAdminSuite) TestUserHandlerAdmin_List_NoUsers() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if s.Equal(http.StatusOK, rec.Code) {
		s.Equal("0", rec.Header().Get("X-Total-Count"))

		var got []models.User
		err := json.Unmarshal(rec.Body.Bytes(), &got)
		s.Require().NoError(err)

		s.Equal(0, len(got))
		s.Equal("<http://example.com/users?page=1&per_page=20>; rel=\"first\"", rec.Header().Get("Link"))
	}
}

func (s *userAdminSuite) TestUserHandlerAdmin_List_MultipleUserIDs() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)

	req := httptest.NewRequest(http.MethodGet, "/users?user_id=b5dd5267-b462-48be-b70d-bcd6f1bbe7a5,e0282f3f-b211-4f0e-b777-6fabc69287c9", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if s.Equal(http.StatusOK, rec.Code) {
		s.Equal("2", rec.Header().Get("X-Total-Count"))

		var got []models.User
		err := json.Unmarshal(rec.Body.Bytes(), &got)
		s.Require().NoError(err)

		s.Equal(2, len(got))
		s.Equal("<http://example.com/users?page=1&per_page=20&user_id=b5dd5267-b462-48be-b70d-bcd6f1bbe7a5%2Ce0282f3f-b211-4f0e-b777-6fabc69287c9>; rel=\"first\"", rec.Header().Get("Link"))
	}
}

func (s *userAdminSuite) TestUserHandlerAdmin_List_SearchDoesNotLeakAcrossTenants() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	err := s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	cfg := test.DefaultConfig
	cfg.MultiTenancy.Enabled = true
	err = cfg.PostProcess()
	s.Require().NoError(err)
	e := NewAdminRouter(&cfg, s.Storage, nil)

	// Tenant 1 fixture data matches "john.doe" on email and "foouser" on username.
	// Tenant 2's user only matches on username ("foouser") and must never appear here.
	req := httptest.NewRequest(http.MethodGet, "/00000000-0000-0000-0000-000000000001/users?email=john.doe&username=foouser", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if s.Equal(http.StatusOK, rec.Code) {
		s.Equal("4", rec.Header().Get("X-Total-Count"))

		var got []models.User
		err := json.Unmarshal(rec.Body.Bytes(), &got)
		s.Require().NoError(err)

		s.Equal(4, len(got))
		for _, u := range got {
			s.NotEqual("11111111-1111-1111-1111-111111111111", u.ID.String(), "tenant 2's user must not leak into tenant 1's search results")
		}
	}
}

func (s *userAdminSuite) TestUserHandlerAdmin_List_InvalidPaginationParam() {
	e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)

	req := httptest.NewRequest(http.MethodGet, "/users?per_page=invalid", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	s.Equal(http.StatusBadRequest, rec.Code)
}

func (s *userAdminSuite) TestUserHandlerAdmin_Create() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	tests := []struct {
		name               string
		body               string
		expectedStatusCode int
	}{
		{
			name:               "success",
			body:               `{"emails": [{"address": "test@test.com", "is_primary": true}]}`,
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "success with user id",
			body:               `{"id": "98a46ea2-51f6-4e30-bd29-8272de77c8c8", "emails": [{"address": "test@test.com", "is_primary": true}]}`,
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "success with multiple emails",
			body:               `{"emails": [{"address": "test@test.com", "is_primary": true}, {"address": "test2@test.com"}]}`,
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "success with created_at",
			body:               `{"emails": [{"address": "test@test.com", "is_primary": true}], "created_at": "2023-06-07T13:42:49.369489Z"}`,
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "with already existing user id",
			body:               `{"id": "b5dd5267-b462-48be-b70d-bcd6f1bbe7a5", "emails": [{"address": "test@test.com", "is_primary": true}]}`,
			expectedStatusCode: http.StatusConflict,
		},
		{
			name:               "with non uuid v4 id",
			body:               `{"id": "customId", "emails": [{"address": "test@test.com", "is_primary": true}]}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "with no emails",
			body:               `{"id": "98a46ea2-51f6-4e30-bd29-8272de77c8c8", "emails": []}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "with missing emails",
			body:               `{"id": "98a46ea2-51f6-4e30-bd29-8272de77c8c8"}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "with no primary email",
			body:               `{"emails": [{"address": "test@test.com"}]}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "with multiple primary emails",
			body:               `{"emails": [{"address": "test@test.com", "is_primary": true"}, {"address": "test2@test.com", "is_primary": true"}]}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "with non unique emails",
			body:               `{"emails": [{"address": "test@test.com", "is_primary": true"}, {"address": "test@test.com"}]}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "with already existing email",
			body:               `{"emails": [{"address": "john.doe@example.com", "is_primary": true}]}`,
			expectedStatusCode: http.StatusConflict,
		},
		{
			name:               "success with username",
			body:               `{"username": "test_user"}`,
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "with already existing username in another case",
			body:               `{"username": "FooUser"}`,
			expectedStatusCode: http.StatusConflict,
		},
		{
			name:               "with invalid username",
			body:               `{"username": "test.user"}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "with username containing a space",
			body:               `{"username": "test user"}`,
			expectedStatusCode: http.StatusBadRequest,
		},
	}

	for _, currentTest := range tests {
		s.Run(currentTest.name, func() {
			s.Require().NoError(s.Storage.MigrateUp())
			cfg := test.DefaultConfig
			err := cfg.PostProcess()
			s.Require().NoError(err)
			e := NewAdminRouter(&cfg, s.Storage, nil)

			err = s.LoadFixtures("../test/fixtures/user_admin")
			s.Require().NoError(err)

			req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(currentTest.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			s.Equal(currentTest.expectedStatusCode, rec.Code)

			err = e.Close()
			s.Require().NoError(err)

			s.Require().NoError(s.Storage.MigrateDown(-1))
		})
	}
}

func (s *userAdminSuite) TestUserHandlerAdmin_Create_LowercasesUsername() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	cfg := test.DefaultConfig
	s.Require().NoError(cfg.PostProcess())
	e := NewAdminRouter(&cfg, s.Storage, nil)

	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(`{"username": " Test_User "}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	s.Require().Equal(http.StatusOK, rec.Code)

	var user admin.User
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &user))
	s.Require().NotNil(user.Username)
	s.Equal("test_user", user.Username.Username)
}

func (s *userAdminSuite) TestUserHandlerAdmin_Create_WithOrganizations() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	const existingOrgID = "cafecafe-0000-0000-0000-000000000001"
	const existingRoleID = "cafecafe-0000-0000-0000-000000000002" // slug "admin"

	tests := []struct {
		name               string
		body               string
		expectedStatusCode int
	}{
		{
			name:               "membership only, no roles",
			body:               `{"emails": [{"address": "org1@test.com", "is_primary": true}], "organizations": [{"id": "` + existingOrgID + `"}]}`,
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "membership with role by slug",
			body:               `{"emails": [{"address": "org2@test.com", "is_primary": true}], "organizations": [{"id": "` + existingOrgID + `", "roles": ["admin"]}]}`,
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "membership with role by id",
			body:               `{"emails": [{"address": "org3@test.com", "is_primary": true}], "organizations": [{"id": "` + existingOrgID + `", "roles": ["` + existingRoleID + `"]}]}`,
			expectedStatusCode: http.StatusOK,
		},
		{
			name:               "unrecognized organization",
			body:               `{"emails": [{"address": "org4@test.com", "is_primary": true}], "organizations": [{"id": "00000000-0000-0000-0000-000000000099"}]}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "unrecognized role",
			body:               `{"emails": [{"address": "org5@test.com", "is_primary": true}], "organizations": [{"id": "` + existingOrgID + `", "roles": ["does-not-exist"]}]}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			// cafecafe-...-0003 is a real organization, but it belongs to
			// tenant 2 - referenced under tenant 1 it must be rejected the
			// same way a nonexistent id is, not resolved across tenants.
			name:               "organization exists but belongs to a different tenant",
			body:               `{"emails": [{"address": "org6@test.com", "is_primary": true}], "organizations": [{"id": "cafecafe-0000-0000-0000-000000000003"}]}`,
			expectedStatusCode: http.StatusBadRequest,
		},
	}

	for _, currentTest := range tests {
		s.Run(currentTest.name, func() {
			s.Require().NoError(s.Storage.MigrateUp())
			cfg := test.DefaultConfig
			err := cfg.PostProcess()
			s.Require().NoError(err)
			e := NewAdminRouter(&cfg, s.Storage, nil)

			err = s.LoadFixtures("../test/fixtures/user_admin")
			s.Require().NoError(err)

			req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(currentTest.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			s.Equal(currentTest.expectedStatusCode, rec.Code)

			err = e.Close()
			s.Require().NoError(err)

			s.Require().NoError(s.Storage.MigrateDown(-1))
		})
	}
}

func (s *userAdminSuite) TestUserHandlerAdmin_Create_WithOrganizations_PersistsMembershipAndRoleBinding() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	s.Require().NoError(s.Storage.MigrateUp())
	defer func() { s.Require().NoError(s.Storage.MigrateDown(-1)) }()

	cfg := test.DefaultConfig
	err := cfg.PostProcess()
	s.Require().NoError(err)
	e := NewAdminRouter(&cfg, s.Storage, nil)
	defer e.Close()

	err = s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	const orgID = "cafecafe-0000-0000-0000-000000000001"
	const roleID = "cafecafe-0000-0000-0000-000000000002"

	body := `{"emails": [{"address": "orgpersist@test.com", "is_primary": true}], "organizations": [{"id": "` + orgID + `", "roles": ["admin"]}]}`
	req := httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)
	s.Require().Equal(http.StatusOK, rec.Code)

	var got map[string]any
	err = json.Unmarshal(rec.Body.Bytes(), &got)
	s.Require().NoError(err)
	publicID := uuid.FromStringOrNil(got["id"].(string))
	s.Require().False(publicID.IsNil())

	tenantID := uuid.FromStringOrNil(config.DefaultTenantID)

	// Membership/role_binding rows are keyed by the internal id, not the
	// public_id returned in the response.
	user, err := s.Storage.GetUserPersister().GetByPublicID(publicID, tenantID)
	s.Require().NoError(err)
	s.Require().NotNil(user)
	userID := user.ID

	membership, err := s.Storage.GetOrganizationMembershipPersister().Get(userID, uuid.FromStringOrNil(orgID), tenantID)
	s.Require().NoError(err)
	s.NotNil(membership)

	binding, err := s.Storage.GetRoleBindingPersister().Get(userID, uuid.FromStringOrNil(roleID), uuid.FromStringOrNil(orgID), tenantID)
	s.Require().NoError(err)
	s.NotNil(binding)

	// The create response itself must already reflect the membership/role
	// binding just persisted, not just the database.
	organizations, ok := got["organizations"].([]any)
	s.Require().True(ok, "response missing organizations")
	s.Require().Len(organizations, 1)
	org := organizations[0].(map[string]any)
	s.Equal(orgID, org["id"])
	roles := org["roles"].([]any)
	s.Require().Len(roles, 1)
	s.Equal("admin", roles[0].(map[string]any)["slug"])
}

func (s *userAdminSuite) TestUserHandlerAdmin_Get_IncludesOrganizations() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	s.Require().NoError(s.Storage.MigrateUp())
	defer func() { s.Require().NoError(s.Storage.MigrateDown(-1)) }()

	e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)
	defer e.Close()

	err := s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	const orgID = "cafecafe-0000-0000-0000-000000000001"
	const memberID = "b5dd5267-b462-48be-b70d-bcd6f1bbe7a5"
	const otherID = "38bf5a00-d7ea-40a5-a5de-48722c148925"

	tenantID := uuid.FromStringOrNil(config.DefaultTenantID)
	membershipID, err := uuid.NewV4()
	s.Require().NoError(err)
	err = s.Storage.GetOrganizationMembershipPersister().Create(models.OrganizationMembership{
		ID:             membershipID,
		TenantID:       tenantID,
		UserID:         uuid.FromStringOrNil(memberID),
		OrganizationID: uuid.FromStringOrNil(orgID),
		CreatedAt:      time.Now(),
	})
	s.Require().NoError(err)

	req := httptest.NewRequest(http.MethodGet, "/users/"+memberID, nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	s.Require().Equal(http.StatusOK, rec.Code)

	var got map[string]any
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	organizations, ok := got["organizations"].([]any)
	s.Require().True(ok, "response missing organizations")
	s.Require().Len(organizations, 1)
	s.Equal(orgID, organizations[0].(map[string]any)["id"])

	// A user with no memberships must omit the field entirely, not return
	// an empty array.
	req2 := httptest.NewRequest(http.MethodGet, "/users/"+otherID, nil)
	rec2 := httptest.NewRecorder()
	e.ServeHTTP(rec2, req2)
	s.Require().Equal(http.StatusOK, rec2.Code)

	var got2 map[string]any
	s.Require().NoError(json.Unmarshal(rec2.Body.Bytes(), &got2))
	_, present := got2["organizations"]
	s.Require().False(present, "organizations should be omitted for a user with no memberships")
}

func (s *userAdminSuite) TestUserHandlerAdmin_List_IncludesOrganizationsPerUser() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	s.Require().NoError(s.Storage.MigrateUp())
	defer func() { s.Require().NoError(s.Storage.MigrateDown(-1)) }()

	e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)
	defer e.Close()

	err := s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	const orgID = "cafecafe-0000-0000-0000-000000000001"
	const memberID = "b5dd5267-b462-48be-b70d-bcd6f1bbe7a5"
	const otherID = "38bf5a00-d7ea-40a5-a5de-48722c148925"

	tenantID := uuid.FromStringOrNil(config.DefaultTenantID)
	membershipID, err := uuid.NewV4()
	s.Require().NoError(err)
	err = s.Storage.GetOrganizationMembershipPersister().Create(models.OrganizationMembership{
		ID:             membershipID,
		TenantID:       tenantID,
		UserID:         uuid.FromStringOrNil(memberID),
		OrganizationID: uuid.FromStringOrNil(orgID),
		CreatedAt:      time.Now(),
	})
	s.Require().NoError(err)

	req := httptest.NewRequest(http.MethodGet, "/users?user_id="+memberID+","+otherID, nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	s.Require().Equal(http.StatusOK, rec.Code)

	var got []map[string]any
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &got))
	s.Require().Len(got, 2)

	byID := map[string]map[string]any{}
	for _, u := range got {
		byID[u["id"].(string)] = u
	}

	memberOrgs, ok := byID[memberID]["organizations"].([]any)
	s.Require().True(ok, "member's response missing organizations")
	s.Require().Len(memberOrgs, 1)

	_, present := byID[otherID]["organizations"]
	s.Require().False(present, "organizations should be omitted for a user with no memberships")
}

// GET /users/{id} and GET /users must include a user's organizations
// whether the deployment runs in single- or multi-tenant mode.
func (s *userAdminSuite) TestUserHandlerAdmin_IncludesOrganizations_MultiTenantRouting() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}
	s.Require().NoError(s.Storage.MigrateUp())
	defer func() { s.Require().NoError(s.Storage.MigrateDown(-1)) }()

	cfg := test.DefaultConfig
	cfg.MultiTenancy.Enabled = true
	err := cfg.PostProcess()
	s.Require().NoError(err)
	e := NewAdminRouter(&cfg, s.Storage, nil)
	defer e.Close()

	err = s.LoadFixtures("../test/fixtures/user_admin")
	s.Require().NoError(err)

	const orgID = "cafecafe-0000-0000-0000-000000000001"
	const memberID = "b5dd5267-b462-48be-b70d-bcd6f1bbe7a5"

	tenantID := uuid.FromStringOrNil(config.DefaultTenantID)
	membershipID, err := uuid.NewV4()
	s.Require().NoError(err)
	err = s.Storage.GetOrganizationMembershipPersister().Create(models.OrganizationMembership{
		ID:             membershipID,
		TenantID:       tenantID,
		UserID:         uuid.FromStringOrNil(memberID),
		OrganizationID: uuid.FromStringOrNil(orgID),
		CreatedAt:      time.Now(),
	})
	s.Require().NoError(err)

	getReq := httptest.NewRequest(http.MethodGet, "/00000000-0000-0000-0000-000000000001/users/"+memberID, nil)
	getRec := httptest.NewRecorder()
	e.ServeHTTP(getRec, getReq)
	s.Require().Equal(http.StatusOK, getRec.Code)

	var getBody map[string]any
	s.Require().NoError(json.Unmarshal(getRec.Body.Bytes(), &getBody))
	getOrgs, ok := getBody["organizations"].([]any)
	s.Require().True(ok, "Get response missing organizations")
	s.Require().Len(getOrgs, 1)
	s.Equal(orgID, getOrgs[0].(map[string]any)["id"])

	listReq := httptest.NewRequest(http.MethodGet, "/00000000-0000-0000-0000-000000000001/users?user_id="+memberID, nil)
	listRec := httptest.NewRecorder()
	e.ServeHTTP(listRec, listReq)
	s.Require().Equal(http.StatusOK, listRec.Code)

	var listBody []map[string]any
	s.Require().NoError(json.Unmarshal(listRec.Body.Bytes(), &listBody))
	s.Require().Len(listBody, 1)
	listOrgs, ok := listBody[0]["organizations"].([]any)
	s.Require().True(ok, "List response missing organizations")
	s.Require().Len(listOrgs, 1)
	s.Equal(orgID, listOrgs[0].(map[string]any)["id"])
}

func (s *userAdminSuite) TestUserHandlerAdmin_Patch_Success() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	tests := []struct {
		name               string
		userID             string
		body               string
		expectedStatusCode int
		verify             func(s *userAdminSuite, rec *httptest.ResponseRecorder)
	}{
		{
			name:               "success all fields",
			userID:             "6be8e0e7-05e6-4223-807b-06fe1d5e7b75",
			body:               `{"username": "newusername", "name": "New Name", "given_name": "New", "family_name": "Name", "picture": "https://example.com/pic.png"}`,
			expectedStatusCode: http.StatusOK,
			verify: func(s *userAdminSuite, rec *httptest.ResponseRecorder) {
				var got map[string]any
				err := json.Unmarshal(rec.Body.Bytes(), &got)
				s.Require().NoError(err)
				s.NotNil(got["username"])
				username := got["username"].(map[string]any)
				s.Equal("newusername", username["username"])
				s.Equal("New Name", got["name"])
				s.Equal("New", got["given_name"])
				s.Equal("Name", got["family_name"])
				s.Equal("https://example.com/pic.png", got["picture"])
			},
		},
		{
			name:               "success clear fields",
			userID:             "6be8e0e7-05e6-4223-807b-06fe1d5e7b75",
			body:               `{"username": null, "name": null, "given_name": null, "family_name": null, "picture": null}`,
			expectedStatusCode: http.StatusOK,
			verify: func(s *userAdminSuite, rec *httptest.ResponseRecorder) {
				var got map[string]any
				err := json.Unmarshal(rec.Body.Bytes(), &got)
				s.Require().NoError(err)
				s.Nil(got["username"])
				s.Empty(got["name"])
				s.Empty(got["given_name"])
				s.Empty(got["family_name"])
				s.Empty(got["picture"])
			},
		},
		{
			name:               "partial update (create username)",
			userID:             "b3210fd8-c71f-4c9d-8123-a58f5f46a07f",
			body:               `{"username": "baruser"}`,
			expectedStatusCode: http.StatusOK,
			verify: func(s *userAdminSuite, rec *httptest.ResponseRecorder) {
				var got map[string]any
				err := json.Unmarshal(rec.Body.Bytes(), &got)
				s.Require().NoError(err)
				s.NotNil(got["username"])
				username := got["username"].(map[string]any)
				s.Equal("baruser", username["username"])
			},
		},
	}

	for _, currentTest := range tests {
		s.Run(currentTest.name, func() {
			s.Require().NoError(s.Storage.MigrateUp())

			e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)

			err := s.LoadFixtures("../test/fixtures/user_admin")
			s.Require().NoError(err)

			req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/users/%s", currentTest.userID), strings.NewReader(currentTest.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			s.Equal(currentTest.expectedStatusCode, rec.Code)
			if currentTest.verify != nil {
				currentTest.verify(s, rec)
			}

			err = e.Close()
			s.Require().NoError(err)

			s.Require().NoError(s.Storage.MigrateDown(-1))
		})
	}
}

func (s *userAdminSuite) TestUserHandlerAdmin_Patch_Failure() {
	if testing.Short() {
		s.T().Skip("skipping test in short mode.")
	}

	tests := []struct {
		name               string
		userID             string
		body               string
		expectedStatusCode int
	}{
		{
			name:               "invalid username",
			userID:             "6be8e0e7-05e6-4223-807b-06fe1d5e7b75",
			body:               `{"username": "invalid username with spaces"}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "invalid picture URL",
			userID:             "6be8e0e7-05e6-4223-807b-06fe1d5e7b75",
			body:               `{"picture": "not-a-url"}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "empty string username",
			userID:             "6be8e0e7-05e6-4223-807b-06fe1d5e7b75",
			body:               `{"username": ""}`,
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "user not found",
			userID:             "00000000-0000-0000-0000-000000000000",
			body:               `{"name": "Does Not Matter"}`,
			expectedStatusCode: http.StatusNotFound,
		},
		{
			name:               "invalid user id",
			userID:             "invalid-uuid",
			body:               `{"name": "Does Not Matter"}`,
			expectedStatusCode: http.StatusBadRequest,
		},
	}

	for _, currentTest := range tests {
		s.Run(currentTest.name, func() {
			s.Require().NoError(s.Storage.MigrateUp())

			e := NewAdminRouter(&test.DefaultConfig, s.Storage, nil)

			err := s.LoadFixtures("../test/fixtures/user_admin")
			s.Require().NoError(err)

			req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/users/%s", currentTest.userID), strings.NewReader(currentTest.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			s.Equal(currentTest.expectedStatusCode, rec.Code)

			err = e.Close()
			s.Require().NoError(err)

			s.Require().NoError(s.Storage.MigrateDown(-1))
		})
	}
}
