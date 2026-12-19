package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"go.yaml.in/yaml/v3"
)

func LoadConfig(opts *Options) (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	path := ""
	if opts.ConfigPath != nil {
		if *opts.ConfigPath == "" {
			return nil, fmt.Errorf("Config path connot be empty, don't use the --config / -c flag to use default config path")
		}
		path = *opts.ConfigPath
	} else {
		path = filepath.Join(homeDir, ".orclet", "config.yaml")
	}

	cfg := &Config{
		Server: "192.168.1.10:9001",
		Token:  "",
		Name: "demo",
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
	}

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	if serverENV, ok := os.LookupEnv("ORCA_SERVER"); ok {
		if serverENV != "" {
			cfg.Server = serverENV
		}
	}
	if tokenENV, ok := os.LookupEnv("ORCA_TOKEN"); ok {
		if tokenENV != "" {
			cfg.Token = tokenENV
		}
	}

	if opts.Server != nil {
		if *opts.Server == "" {
			return nil, fmt.Errorf("Server Address cannot be empty, don't use the --server / -s option to use default address")
		}
		cfg.Server = *opts.Server
	}

	if opts.Token != nil {
		if *opts.Token == "" {
			return nil, fmt.Errorf("Token cannot be empty, don't use the --token / -t flag to use token value stored in config")
		}
		cfg.Token = *opts.Token
	}

	if opts.Address != nil {
		if *opts.Address == "" {
			return nil, fmt.Errorf("Advertise Address cannot be empty, don't use the --advertise-adress / -a flag to use default address")
		}
		cfg.Address = opts.Address
	}

	if opts.Name != nil {
		if *opts.Name == "" {
			return nil, fmt.Errorf("Name cannot be empty")
		}
		cfg.Name = *opts.Name
	}

	if opts.CapacityCPU != nil {
		if *opts.CapacityCPU == "" {
			return nil, fmt.Errorf("Capacity Cpu cannot be empty, don't use the --capacity-cpu / -p flag to use default value")
		}
		value, err  := strconv.ParseInt(*opts.CapacityCPU, 10, 0)
		if err != nil {
			return nil, err
		}
		if value == 0 {
			return nil, fmt.Errorf("Capacity Cpu cannot be 0, don't use the --capacity-cpu / -p flag to use default value")
		}
		cfg.CapacityCPU = &value
	}

	if opts.CapacityMemory != nil {
		if *opts.CapacityMemory == "" {
			return nil, fmt.Errorf("Capacity Memory cannot be empty, don't use the --capacity-memory / -m flag to use default value")
		}
		value, err  := strconv.ParseInt(*opts.CapacityMemory, 10, 0)
		if err != nil {
			return nil, err
		}
		if value == 0 {
			return nil, fmt.Errorf("Capacity Memory cannot be 0, don't use the --capacity-memory / -m flag to use default value")
		}
		cfg.CapacityMemory = &value
	}

	// if opts.DockerSocket != nil {
	// 	if *opts.DockerSocket == "" {
	// 		return nil, fmt.Errorf("Data Direcotory cannot be empty, don't use the --data-dir / -d flag to use default data direcotory")
	// 	}
	// 	cfg.DockerSocket = *opts.DockerSocket
	// }

	// fmt.Printf("\n%#v\n", cfg)

	return cfg, nil
}

