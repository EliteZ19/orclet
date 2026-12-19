package config

type Config struct {
	Server         string  `yaml:"server"`
	Token          string  `yaml:"token"`
	Name           string  `yaml:"name"`
	Address        *string `yaml:"address,omitempty"`
	CapacityCPU    *int64  `yaml:"capacity_cpu,omitempty"`
	CapacityMemory *int64  `yaml:"capacity_memory,omitempty"`
}

type Options struct {
	ConfigPath     *string
	Token          *string
	Server         *string
	Name           *string
	Address        *string
	DockerSocket   *string
	CapacityCPU    *string
	CapacityMemory *string
}
