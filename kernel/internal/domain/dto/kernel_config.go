package dto

type KernelConfig struct {
	IpMemory                    string `yaml:"ip_memory"`
	PortMemory                  int    `yaml:"port_memory"`
	IpKernel                    string `yaml:"ip_kernel"`
	PortKernel                  int    `yaml:"port_kernel"`
	ShortTermSchedulerAlgorithm string `yaml:"scheduler_algorithm"`
	LongTermSchedulerAlgorithm  string `yaml:"ready_ingress_algorithm"`
	Alpha                       string `yaml:"alpha"`
	InitialEstimate             int    `yaml:"initial_estimate"`
	SuspensionTime              int    `yaml:"suspension_time"`
	LogLevel                    string `yaml:"log_level"`
	IoOperationSecondsTimeout   int    `yaml:"io_operation_seconds_timeout"`
}
