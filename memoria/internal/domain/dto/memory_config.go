package dto

type MemoryConfig struct {
	IpKernel   string `yaml:"ip_kernel"`
	PortKernel int    `yaml:"port_kernel"`
	PortIo     int    `yaml:"port_io"`
	IpIo       string `yaml:"ip_io"`
	LogLevel   string `yaml:"log_level"`
}
