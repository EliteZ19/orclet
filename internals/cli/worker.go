package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/EliteZ19/orclet/internals/config"
	"github.com/EliteZ19/orclet/internals/runtime"
	winsvc "github.com/EliteZ19/orclet/internals/svc"
	"github.com/spf13/cobra"
	"golang.org/x/sys/windows/svc"
)

var (
	workerCmd = &cobra.Command{
		Use:   "worker",
		Short: "This command is used for starting the worker agent",
		Long:  ``,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts, err := initParams(cmd)
			if err != nil {
				return nil
			}
			cfg, err := config.LoadConfig(opts)
			if err != nil {
				return err
			}

			isService, err := svc.IsWindowsService()
			if err != nil {
				return err
			}

			if isService {
				return svc.Run("Orclet", &winsvc.OrcletService{
					RunWorker: func(ctx context.Context) error {
						return runtime.WorkerRuntime(ctx, cfg)
					},
				})
			}

			ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer cancel()

			return runtime.WorkerRuntime(ctx, cfg)
		},
	}
)

func init() {
	workerCmd.Flags().StringP("config", "c", "", "Config path")
	workerCmd.Flags().StringP("token", "t", "", "Bearer Token")
	workerCmd.Flags().StringP("server", "s", "", "Orca Server Address")
	workerCmd.Flags().StringP("name", "n", "", "Worker Name")
	workerCmd.Flags().StringP("address", "a", "", "Worker address")
	workerCmd.Flags().StringP("docker-socket", "d", "", "Docker Socket")
	workerCmd.Flags().StringP("capacity-cpu", "p", "", "CPU capacity")
	workerCmd.Flags().StringP("capacity-memory", "m", "", "Memory capacity")

	workerCmd.MarkFlagRequired("name")
}

func initParams(cmd *cobra.Command) (*config.Options, error) {
	opts := config.Options{}

	if cmd.Flags().Changed("name") {
		name, err := cmd.Flags().GetString("name")
		if err != nil {
			return nil, err
		}
		opts.Name = &name
	}

	if cmd.Flags().Changed("server") {
		server, err := cmd.Flags().GetString("server")
		if err != nil {
			return nil, err
		}
		opts.Server = &server
	}

	if cmd.Flags().Changed("token") {
		token, err := cmd.Flags().GetString("token")
		if err != nil {
			return nil, err
		}
		opts.Token = &token
	}

	if cmd.Flags().Changed("address") {
		address, err := cmd.Flags().GetString("address")
		if err != nil {
			return nil, err
		}
		opts.Address = &address
	}

	if cmd.Flags().Changed("docker-socket") {
		dockerSocket, err := cmd.Flags().GetString("docker-socket")
		if err != nil {
			return nil, err
		}
		opts.DockerSocket = &dockerSocket
	}

	if cmd.Flags().Changed("config") {
		config, err := cmd.Flags().GetString("config")
		if err != nil {
			return nil, err
		}
		opts.ConfigPath = &config
	}

	if cmd.Flags().Changed("capacity-cpu") {
		capacityCPU, err := cmd.Flags().GetString("capacity-cpu")
		if err != nil {
			return nil, err
		}
		opts.CapacityCPU = &capacityCPU
	}

	if cmd.Flags().Changed("capacity-memory") {
		capacityMemory, err := cmd.Flags().GetString("capacity-memory")
		if err != nil {
			return nil, err
		}
		opts.CapacityMemory = &capacityMemory
	}

	return &opts, nil
}
