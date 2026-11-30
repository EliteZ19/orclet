package cli

import "github.com/spf13/cobra"

var (
	workerCmd = &cobra.Command{
		Use: "worker",
		Short: "This command is used for starting the worker agent",
		Long: ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			println("not immplemented yet")
			
			return nil
		},
	}

	configPath     string
	token          string
	server         string
	name           string
	address        string
	dockerSocket   string
	capacityCPU    string
	capacityMemory string
)

func init() {
	workerCmd.Flags().StringVarP(&configPath, "config", "c", "", "Config path")
	workerCmd.Flags().StringVarP(&token, "token", "t", "", "Bearer Token")
	workerCmd.Flags().StringVarP(&server, "server", "s", "","Orca Server Address")
	workerCmd.Flags().StringVarP(&name, "name", "n", "","Worker Name")
	workerCmd.Flags().StringVarP(&address, "address", "a", "", "Worker address")
	workerCmd.Flags().StringVarP(&dockerSocket, "docker-socket", "d", "", "Docker Socket")
	workerCmd.Flags().StringVarP(&capacityCPU, "capacity-cpu", "p", "","CPU capacity")
	workerCmd.Flags().StringVarP(&capacityMemory, "capacity-memory", "m", "","Memory capacity")
}
