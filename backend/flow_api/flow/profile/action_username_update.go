package profile

import (
	"fmt"

	auditlog "github.com/teamhanko/hanko/backend/v3/audit_log"
	"github.com/teamhanko/hanko/backend/v3/flow_api/flow/shared"
	"github.com/teamhanko/hanko/backend/v3/flow_api/services"
	"github.com/teamhanko/hanko/backend/v3/flowpilot"
	"github.com/teamhanko/hanko/backend/v3/persistence/models"
	"github.com/teamhanko/hanko/backend/v3/webhooks/events"
	"github.com/teamhanko/hanko/backend/v3/webhooks/utils"
)

type UsernameUpdate struct {
	shared.Action
}

func (a UsernameUpdate) GetName() flowpilot.ActionName {
	return shared.ActionUsernameUpdate
}

func (a UsernameUpdate) GetDescription() string {
	return "Update an existing username."
}

func (a UsernameUpdate) Initialize(c flowpilot.InitializationContext) {
	deps := a.GetDeps(c)

	userModel, ok := c.Get("session_user").(*models.User)
	if !ok {
		c.SuspendAction()
		return
	}

	if !deps.Cfg.Username.Enabled || userModel.Username == nil {
		c.SuspendAction()
		return
	}

	c.AddInputs(flowpilot.StringInput("username").
		Preserve(true).
		Required(true).
		MinLength(deps.Cfg.Username.MinLength).
		MaxLength(deps.Cfg.Username.MaxLength).
		TrimSpace(true).
		LowerCase(true))
}

func (a UsernameUpdate) Execute(c flowpilot.ExecutionContext) error {
	deps := a.GetDeps(c)

	if valid := c.ValidateInputData(); !valid {
		return c.Error(flowpilot.ErrorFormDataInvalid)
	}

	userModel, ok := c.Get("session_user").(*models.User)
	if !ok {
		return c.Error(flowpilot.ErrorOperationNotPermitted)
	}

	username := c.Input().Get("username").String()

	if !services.ValidateUsername(username) {
		c.Input().SetError("username", shared.ErrorInvalidUsername)
		return c.Error(flowpilot.ErrorFormDataInvalid)
	}

	duplicateUsername, err := deps.Persister.GetUsernamePersisterWithConnection(deps.Tx).GetByName(username, deps.TenantID)
	if err != nil {
		return fmt.Errorf("failed to get user from db: %w", err)
	}

	if duplicateUsername != nil && duplicateUsername.ID.String() != userModel.ID.String() {
		c.Input().SetError("username", shared.ErrorUsernameAlreadyExists)
		return c.Error(flowpilot.ErrorFormDataInvalid)
	}

	usernameModel := &models.Username{
		ID:       userModel.Username.ID,
		UserId:   userModel.ID,
		TenantID: userModel.Username.TenantID,
		Username: username,
	}

	err = deps.Persister.GetUsernamePersisterWithConnection(deps.Tx).Update(usernameModel)
	if err != nil {
		return fmt.Errorf("failed to update username: %w", err)
	}
	userModel.SetUsername(usernameModel)

	err = deps.AuditLogger.CreateWithConnection(
		deps.Tx,
		deps.HttpContext,
		models.AuditLogUsernameChanged,
		&models.User{ID: userModel.ID, PublicID: userModel.PublicID},
		nil,
		deps.TenantID,
		auditlog.Detail("username", usernameModel.Username),
		auditlog.Detail("flow_id", c.GetFlowID()))

	if err != nil {
		return fmt.Errorf("could not create audit log: %w", err)
	}

	utils.NotifyUserChange(deps.HttpContext, deps.Tx, deps.Persister, events.UserUsernameUpdate, userModel.ID)

	return c.Continue(shared.StateProfileInit)
}
