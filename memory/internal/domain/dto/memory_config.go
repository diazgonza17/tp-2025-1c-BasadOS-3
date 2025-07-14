package dto

type MemoryConfig struct {
	PortMemory     int    `yaml:"port_memory"`
	IpMemory       string `yaml:"ip_memory"`
	IpKernel       string `yaml:"ip_kernel"`
	PortKernel     int    `yaml:"port_kernel"`
	MemorySize     int    `yaml:"memory_size"`
	PageSize       int    `yaml:"page_size"`
	EntriesPerPage int    `yaml:"entries_per_page"`
	NumberOfLevels int    `yaml:"number_of_levels"`
	MemoryDelay    int    `yaml:"memory_delay"`
	SwapfilePath   string `yaml:"swapfile_path"`
	SwapDelay      int    `yaml:"swap_delay"`
	LogLevel       string `yaml:"log_level"`
	DumpPath       string `yaml:"dump_path"`
}
