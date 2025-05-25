package dto

type IoConfig struct {
	IpKernel   string `yaml:"ip_kernel"`
	PortKernel int    `yaml:"port_kernel"`
	PortIo     int    `yaml:"port_io"`
	IpIo       string `yaml:"ip_io"`
	LogLevel   string `yaml:"log_level"`
	MaxIoQueue int    `yaml:"max_io_queue"`
	DeviceName string `yaml:"device_name"`
}
