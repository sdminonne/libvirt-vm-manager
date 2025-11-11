package vm

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestConfigYAMLMarshaling(t *testing.T) {
	tests := []struct {
		name   string
		config Config
	}{
		{
			name: "complete config",
			config: Config{
				Name:        "test-vm",
				Memory:      2048,
				VCPUs:       2,
				DiskPath:    "/var/lib/libvirt/images/test.qcow2",
				DiskSize:    20,
				NetworkType: "default",
				OSVariant:   "ubuntu22.04",
			},
		},
		{
			name: "config with bridge",
			config: Config{
				Name:        "bridge-vm",
				Memory:      4096,
				VCPUs:       4,
				DiskPath:    "/var/lib/libvirt/images/bridge.qcow2",
				DiskSize:    40,
				NetworkType: "bridge",
				Bridge:      "br0",
				OSVariant:   "ubuntu20.04",
			},
		},
		{
			name: "config with ISO",
			config: Config{
				Name:        "iso-vm",
				Memory:      2048,
				VCPUs:       2,
				DiskPath:    "/var/lib/libvirt/images/iso.qcow2",
				DiskSize:    20,
				NetworkType: "default",
				OSVariant:   "ubuntu22.04",
				ISOPath:     "/path/to/ubuntu.iso",
			},
		},
		{
			name: "config with cloud-init",
			config: Config{
				Name:        "cloud-vm",
				Memory:      2048,
				VCPUs:       2,
				DiskPath:    "/var/lib/libvirt/images/cloud.qcow2",
				DiskSize:    20,
				NetworkType: "default",
				OSVariant:   "ubuntu22.04",
				CloudInit: &CloudInit{
					UserData:      "/path/to/user-data",
					MetaData:      "/path/to/meta-data",
					NetworkConfig: "/path/to/network-config",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal to YAML
			data, err := yaml.Marshal(&tt.config)
			if err != nil {
				t.Fatalf("Failed to marshal config: %v", err)
			}

			// Unmarshal back
			var unmarshaled Config
			if err := yaml.Unmarshal(data, &unmarshaled); err != nil {
				t.Fatalf("Failed to unmarshal config: %v", err)
			}

			// Validate key fields
			if unmarshaled.Name != tt.config.Name {
				t.Errorf("Name = %v, want %v", unmarshaled.Name, tt.config.Name)
			}
			if unmarshaled.Memory != tt.config.Memory {
				t.Errorf("Memory = %v, want %v", unmarshaled.Memory, tt.config.Memory)
			}
			if unmarshaled.VCPUs != tt.config.VCPUs {
				t.Errorf("VCPUs = %v, want %v", unmarshaled.VCPUs, tt.config.VCPUs)
			}
			if unmarshaled.DiskPath != tt.config.DiskPath {
				t.Errorf("DiskPath = %v, want %v", unmarshaled.DiskPath, tt.config.DiskPath)
			}
			if unmarshaled.DiskSize != tt.config.DiskSize {
				t.Errorf("DiskSize = %v, want %v", unmarshaled.DiskSize, tt.config.DiskSize)
			}
			if unmarshaled.NetworkType != tt.config.NetworkType {
				t.Errorf("NetworkType = %v, want %v", unmarshaled.NetworkType, tt.config.NetworkType)
			}
			if unmarshaled.Bridge != tt.config.Bridge {
				t.Errorf("Bridge = %v, want %v", unmarshaled.Bridge, tt.config.Bridge)
			}
			if unmarshaled.OSVariant != tt.config.OSVariant {
				t.Errorf("OSVariant = %v, want %v", unmarshaled.OSVariant, tt.config.OSVariant)
			}
			if unmarshaled.ISOPath != tt.config.ISOPath {
				t.Errorf("ISOPath = %v, want %v", unmarshaled.ISOPath, tt.config.ISOPath)
			}

			// Check CloudInit if present
			if tt.config.CloudInit != nil {
				if unmarshaled.CloudInit == nil {
					t.Fatal("CloudInit should not be nil after unmarshaling")
				}
				if unmarshaled.CloudInit.UserData != tt.config.CloudInit.UserData {
					t.Errorf("CloudInit.UserData = %v, want %v",
						unmarshaled.CloudInit.UserData, tt.config.CloudInit.UserData)
				}
				if unmarshaled.CloudInit.MetaData != tt.config.CloudInit.MetaData {
					t.Errorf("CloudInit.MetaData = %v, want %v",
						unmarshaled.CloudInit.MetaData, tt.config.CloudInit.MetaData)
				}
				if unmarshaled.CloudInit.NetworkConfig != tt.config.CloudInit.NetworkConfig {
					t.Errorf("CloudInit.NetworkConfig = %v, want %v",
						unmarshaled.CloudInit.NetworkConfig, tt.config.CloudInit.NetworkConfig)
				}
			}
		})
	}
}

func TestConfigYAMLUnmarshaling(t *testing.T) {
	yamlData := `
name: test-vm
memory: 2048
vcpus: 2
disk_path: /var/lib/libvirt/images/test.qcow2
disk_size: 20
network_type: default
os_variant: ubuntu22.04
`

	var config Config
	if err := yaml.Unmarshal([]byte(yamlData), &config); err != nil {
		t.Fatalf("Failed to unmarshal YAML: %v", err)
	}

	if config.Name != "test-vm" {
		t.Errorf("Name = %v, want test-vm", config.Name)
	}
	if config.Memory != 2048 {
		t.Errorf("Memory = %v, want 2048", config.Memory)
	}
	if config.VCPUs != 2 {
		t.Errorf("VCPUs = %v, want 2", config.VCPUs)
	}
	if config.DiskPath != "/var/lib/libvirt/images/test.qcow2" {
		t.Errorf("DiskPath = %v, want /var/lib/libvirt/images/test.qcow2", config.DiskPath)
	}
	if config.DiskSize != 20 {
		t.Errorf("DiskSize = %v, want 20", config.DiskSize)
	}
	if config.NetworkType != "default" {
		t.Errorf("NetworkType = %v, want default", config.NetworkType)
	}
	if config.OSVariant != "ubuntu22.04" {
		t.Errorf("OSVariant = %v, want ubuntu22.04", config.OSVariant)
	}
}

func TestCloudInitYAMLUnmarshaling(t *testing.T) {
	yamlData := `
name: cloud-vm
memory: 2048
vcpus: 2
disk_path: /var/lib/libvirt/images/cloud.qcow2
disk_size: 20
network_type: default
os_variant: ubuntu22.04
cloud_init:
  user_data: /path/to/user-data
  meta_data: /path/to/meta-data
  network_config: /path/to/network-config
`

	var config Config
	if err := yaml.Unmarshal([]byte(yamlData), &config); err != nil {
		t.Fatalf("Failed to unmarshal YAML: %v", err)
	}

	if config.CloudInit == nil {
		t.Fatal("CloudInit should not be nil")
	}

	if config.CloudInit.UserData != "/path/to/user-data" {
		t.Errorf("UserData = %v, want /path/to/user-data", config.CloudInit.UserData)
	}
	if config.CloudInit.MetaData != "/path/to/meta-data" {
		t.Errorf("MetaData = %v, want /path/to/meta-data", config.CloudInit.MetaData)
	}
	if config.CloudInit.NetworkConfig != "/path/to/network-config" {
		t.Errorf("NetworkConfig = %v, want /path/to/network-config", config.CloudInit.NetworkConfig)
	}
}

func TestVMInfo(t *testing.T) {
	// Test VMInfo struct creation and field access
	info := VMInfo{
		Name:   "test-vm",
		State:  "running",
		Memory: 2048,
		VCPUs:  2,
	}

	if info.Name != "test-vm" {
		t.Errorf("Name = %v, want test-vm", info.Name)
	}
	if info.State != "running" {
		t.Errorf("State = %v, want running", info.State)
	}
	if info.Memory != 2048 {
		t.Errorf("Memory = %v, want 2048", info.Memory)
	}
	if info.VCPUs != 2 {
		t.Errorf("VCPUs = %v, want 2", info.VCPUs)
	}
}
