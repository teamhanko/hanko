package tenant

import (
	"github.com/spf13/cobra"
)

func NewTenantCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "tenant",
		Short: "Tools for managing tenants",
	}
}

func NewConfigCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Tools for managing tenant configs",
	}
}

func RegisterCommands(parent *cobra.Command) {
	tenantCmd := NewTenantCommand()
	configCmd := NewConfigCommand()
	configCmd.AddCommand(NewConfigInitCommand())
	tenantCmd.AddCommand(configCmd)
	parent.AddCommand(tenantCmd)
}
