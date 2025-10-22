package ecs

import "github.com/spf13/cobra"

// NewECSCmd returns the ECS command group
func NewECSCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ecs",
		Short: "Manage ECS services",
	}
	cmd.AddCommand(restartCmd())
	return cmd
}
