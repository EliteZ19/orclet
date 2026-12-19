package cli

import (
	"log"

	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{
		Use: "orclet",
		Short: "This is a worket agent for the orca container orchestrator",
		Long: `This is a worket agent for the orca container orchestrator
Orclet only works together with orca container orchestrator daemon
This is a Worker Node CLI`,
		RunE: func(cmd *cobra.Command, args []string) error {
			println(cmd.Long)

			return nil
		},
	}
)

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func init() {
	rootCmd.AddCommand(workerCmd)
	//TODO: add command to automacically install the binary as a windows service, uninstall it, start the service and stop the service
}
