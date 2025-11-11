package vm

// Config represents the VM configuration
type Config struct {
	Name        string       `yaml:"name"`
	Memory      uint         `yaml:"memory"`       // Memory in MB
	VCPUs       uint         `yaml:"vcpus"`        // Number of virtual CPUs
	DiskPath    string       `yaml:"disk_path"`    // Path to disk image
	DiskSize    uint         `yaml:"disk_size"`    // Disk size in GB
	NetworkType string       `yaml:"network_type"` // Network type: default, bridge, nat
	Bridge      string       `yaml:"bridge"`       // Bridge name if network_type is bridge
	OSVariant   string       `yaml:"os_variant"`   // OS variant (e.g., ubuntu20.04)
	ISOPath     string       `yaml:"iso_path"`     // Path to installation ISO (optional)
	CloudInit   *CloudInit   `yaml:"cloud_init"`   // Cloud-init configuration (optional)
}

// CloudInit represents cloud-init configuration
type CloudInit struct {
	UserData     string `yaml:"user_data"`      // Path to user-data file
	MetaData     string `yaml:"meta_data"`      // Path to meta-data file
	NetworkConfig string `yaml:"network_config"` // Path to network-config file
}

// VMInfo represents information about a VM
type VMInfo struct {
	Name   string
	State  string
	Memory uint
	VCPUs  uint
}
