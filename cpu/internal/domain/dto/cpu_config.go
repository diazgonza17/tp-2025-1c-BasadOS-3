package dto

type CpuConfig struct {
	IpCpu            string `yaml:"ip_cpu"`
	PortCpu          int    `yaml:"port_cpu"`
	IpMemory         string `yaml:"ip_memory"`
	PortMemory       int    `yaml:"port_memory"`
	IpKernel         string `yaml:"ip_kernel"`
	PortKernel       int    `yaml:"port_kernel"`
	TlbEntries       int    `yaml:"tlb_entries"`
	TlbReplacement   string `yaml:"tlb_replacement"`
	CacheEntries     int    `yaml:"cache_entries"`
	CacheReplacement string `yaml:"cache_replacement"`
	CacheDelay       int    `yaml:"cache_delay"`
	PageSize         int    `yaml:"page_size"`
	EntriesPerPage   int    `yaml:"entries_per_page"`
	NumberOfLevels   int    `yaml:"number_of_levels"`
	LogLevel         string `yaml:"log_level"`
	CpuName          string `yaml:"cpu_name,omitempty"`
}
