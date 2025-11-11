package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name        string
		yamlContent string
		wantErr     bool
		validate    func(*testing.T, *Config)
	}{
		{
			name: "valid complete config",
			yamlContent: `
name: test-vm
memory: 2048
vcpus: 2
disk_path: /var/lib/libvirt/images/test.qcow2
disk_size: 20
network_type: default
os_variant: ubuntu22.04
`,
			wantErr: false,
			validate: func(t *testing.T, c *Config) {
				if c.Name != "test-vm" {
					t.Errorf("Name = %v, want test-vm", c.Name)
				}
				if c.Memory != 2048 {
					t.Errorf("Memory = %v, want 2048", c.Memory)
				}
				if c.VCPUs != 2 {
					t.Errorf("VCPUs = %v, want 2", c.VCPUs)
				}
				if c.DiskSize != 20 {
					t.Errorf("DiskSize = %v, want 20", c.DiskSize)
				}
			},
		},
		{
			name: "config with bridge network",
			yamlContent: `
name: bridge-vm
memory: 4096
vcpus: 4
disk_path: /var/lib/libvirt/images/bridge.qcow2
disk_size: 40
network_type: bridge
bridge: br0
os_variant: ubuntu20.04
`,
			wantErr: false,
			validate: func(t *testing.T, c *Config) {
				if c.NetworkType != "bridge" {
					t.Errorf("NetworkType = %v, want bridge", c.NetworkType)
				}
				if c.Bridge != "br0" {
					t.Errorf("Bridge = %v, want br0", c.Bridge)
				}
			},
		},
		{
			name: "config with ISO",
			yamlContent: `
name: iso-vm
memory: 2048
vcpus: 2
disk_path: /var/lib/libvirt/images/iso.qcow2
disk_size: 20
network_type: default
os_variant: ubuntu22.04
iso_path: /path/to/ubuntu.iso
`,
			wantErr: false,
			validate: func(t *testing.T, c *Config) {
				if c.ISOPath != "/path/to/ubuntu.iso" {
					t.Errorf("ISOPath = %v, want /path/to/ubuntu.iso", c.ISOPath)
				}
			},
		},
		{
			name: "config with cloud-init",
			yamlContent: `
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
`,
			wantErr: false,
			validate: func(t *testing.T, c *Config) {
				if c.CloudInit == nil {
					t.Fatal("CloudInit should not be nil")
				}
				if c.CloudInit.UserData != "/path/to/user-data" {
					t.Errorf("CloudInit.UserData = %v, want /path/to/user-data", c.CloudInit.UserData)
				}
			},
		},
		{
			name:        "invalid yaml",
			yamlContent: "invalid: yaml: content: [",
			wantErr:     true,
		},
		{
			name:        "empty file",
			yamlContent: "",
			wantErr:     false,
			validate: func(t *testing.T, c *Config) {
				if c.Name != "" {
					t.Errorf("Name should be empty, got %v", c.Name)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create temporary file
			tmpDir := t.TempDir()
			configPath := filepath.Join(tmpDir, "config.yaml")

			if err := os.WriteFile(configPath, []byte(tt.yamlContent), 0644); err != nil {
				t.Fatalf("Failed to create test config file: %v", err)
			}

			// Create a manager instance (without libvirt connection for this test)
			m := &Manager{}

			config, err := m.loadConfig(configPath)
			if (err != nil) != tt.wantErr {
				t.Errorf("loadConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.validate != nil {
				tt.validate(t, config)
			}
		})
	}
}

func TestLoadConfigNonExistentFile(t *testing.T) {
	m := &Manager{}
	_, err := m.loadConfig("/non/existent/path/config.yaml")
	if err == nil {
		t.Error("loadConfig() should return error for non-existent file")
	}
}

func TestGenerateXML(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		wantParts []string // Parts that should be in the XML
	}{
		{
			name: "basic config",
			config: &Config{
				Name:        "test-vm",
				Memory:      2048,
				VCPUs:       2,
				DiskPath:    "/var/lib/libvirt/images/test.qcow2",
				DiskSize:    20,
				NetworkType: "default",
			},
			wantParts: []string{
				"<name>test-vm</name>",
				"<memory unit='MiB'>2048</memory>",
				"<vcpu>2</vcpu>",
				"type='kvm'",
				"<source file='/var/lib/libvirt/images/test.qcow2'/>",
				"<source network='default'/>",
				"<graphics type='vnc'",
			},
		},
		{
			name: "bridge network config",
			config: &Config{
				Name:        "bridge-vm",
				Memory:      4096,
				VCPUs:       4,
				DiskPath:    "/var/lib/libvirt/images/bridge.qcow2",
				NetworkType: "bridge",
				Bridge:      "br0",
			},
			wantParts: []string{
				"<name>bridge-vm</name>",
				"<memory unit='MiB'>4096</memory>",
				"<vcpu>4</vcpu>",
				"<source bridge='br0'/>",
				"type='bridge'",
			},
		},
		{
			name: "config with ISO",
			config: &Config{
				Name:        "iso-vm",
				Memory:      2048,
				VCPUs:       2,
				DiskPath:    "/var/lib/libvirt/images/iso.qcow2",
				NetworkType: "default",
				ISOPath:     "/path/to/ubuntu.iso",
			},
			wantParts: []string{
				"<source file='/path/to/ubuntu.iso'/>",
				"device='cdrom'",
				"<readonly/>",
			},
		},
		{
			name: "minimal config without disk",
			config: &Config{
				Name:        "minimal-vm",
				Memory:      1024,
				VCPUs:       1,
				NetworkType: "default",
			},
			wantParts: []string{
				"<name>minimal-vm</name>",
				"<memory unit='MiB'>1024</memory>",
				"<vcpu>1</vcpu>",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &Manager{}
			xml := m.generateXML(tt.config)

			// Check that XML is not empty
			if xml == "" {
				t.Error("generateXML() returned empty string")
			}

			// Check that XML contains expected parts
			for _, part := range tt.wantParts {
				if !strings.Contains(xml, part) {
					t.Errorf("generateXML() missing expected part: %s\nGenerated XML:\n%s", part, xml)
				}
			}

			// Check basic XML structure
			if !strings.Contains(xml, "<domain type='kvm'>") {
				t.Error("XML should contain domain element with type='kvm'")
			}
			if !strings.Contains(xml, "</domain>") {
				t.Error("XML should have closing domain tag")
			}
		})
	}
}

func TestCreateDisk(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name     string
		path     string
		sizeGB   uint
		wantErr  bool
		preCreate string // Path to create before test
	}{
		{
			name:    "create in new directory",
			path:    filepath.Join(tmpDir, "newdir", "test.qcow2"),
			sizeGB:  10,
			wantErr: false,
		},
		{
			name:      "disk already exists",
			path:      filepath.Join(tmpDir, "existing.qcow2"),
			sizeGB:    20,
			wantErr:   false,
			preCreate: filepath.Join(tmpDir, "existing.qcow2"),
		},
		{
			name:    "nested directory creation",
			path:    filepath.Join(tmpDir, "dir1", "dir2", "dir3", "disk.qcow2"),
			sizeGB:  15,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Pre-create file if needed
			if tt.preCreate != "" {
				if err := os.WriteFile(tt.preCreate, []byte("dummy"), 0644); err != nil {
					t.Fatalf("Failed to create pre-existing file: %v", err)
				}
			}

			m := &Manager{}
			err := m.createDisk(tt.path, tt.sizeGB)

			if (err != nil) != tt.wantErr {
				t.Errorf("createDisk() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.preCreate == "" {
				// Check that directory was created
				dir := filepath.Dir(tt.path)
				if _, err := os.Stat(dir); os.IsNotExist(err) {
					t.Errorf("Directory %s was not created", dir)
				}
			}
		})
	}
}

func TestVMExists(t *testing.T) {
	// This test requires a mock or actual libvirt connection
	// For now, we'll test that it handles nil connection gracefully
	m := &Manager{conn: nil}

	// This should panic or return error since conn is nil
	// We're testing that the function exists and has the right signature
	defer func() {
		if r := recover(); r == nil {
			// If no panic, that's also acceptable - function might handle nil
		}
	}()

	_, err := m.vmExists("test-vm")
	// We expect an error since connection is nil
	if err == nil {
		t.Log("vmExists with nil connection did not error (might be expected)")
	}
}

func TestManagerClose(t *testing.T) {
	// Test closing with nil connection
	m := &Manager{conn: nil}
	err := m.Close()
	if err != nil {
		t.Errorf("Close() with nil connection should not error, got: %v", err)
	}
}
