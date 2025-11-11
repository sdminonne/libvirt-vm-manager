package vm

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
	"libvirt.org/go/libvirt"
)

// Manager handles VM operations
type Manager struct {
	conn *libvirt.Connect
}

// NewManager creates a new VM manager
func NewManager(uri string) (*Manager, error) {
	conn, err := libvirt.NewConnect(uri)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to libvirt: %w", err)
	}

	return &Manager{conn: conn}, nil
}

// Close closes the libvirt connection
func (m *Manager) Close() error {
	if m.conn != nil {
		_, err := m.conn.Close()
		return err
	}
	return nil
}

// CreateFromConfig creates a VM from a configuration file
func (m *Manager) CreateFromConfig(configPath string) error {
	config, err := m.loadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	return m.CreateVM(config)
}

// CreateVM creates a new VM with the given configuration
func (m *Manager) CreateVM(config *Config) error {
	// Check if VM already exists
	exists, err := m.vmExists(config.Name)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("VM '%s' already exists", config.Name)
	}

	// Create disk if it doesn't exist
	if config.DiskPath != "" {
		if err := m.createDisk(config.DiskPath, config.DiskSize); err != nil {
			return fmt.Errorf("failed to create disk: %w", err)
		}
	}

	// Generate XML domain definition
	xmlConfig := m.generateXML(config)

	// Define and start the domain
	domain, err := m.conn.DomainDefineXML(xmlConfig)
	if err != nil {
		return fmt.Errorf("failed to define domain: %w", err)
	}

	if err := domain.Create(); err != nil {
		return fmt.Errorf("failed to start domain: %w", err)
	}

	return nil
}

// ConfigureVM updates the configuration of an existing VM
func (m *Manager) ConfigureVM(name string, configPath string) error {
	config, err := m.loadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Get the domain
	domain, err := m.conn.LookupDomainByName(name)
	if err != nil {
		return fmt.Errorf("VM '%s' not found: %w", name, err)
	}
	defer domain.Free()

	// Check if domain is running
	state, _, err := domain.GetState()
	if err != nil {
		return fmt.Errorf("failed to get domain state: %w", err)
	}

	// Shutdown if running
	if state == libvirt.DOMAIN_RUNNING {
		if err := domain.Shutdown(); err != nil {
			return fmt.Errorf("failed to shutdown domain: %w", err)
		}
	}

	// Undefine the domain
	if err := domain.Undefine(); err != nil {
		return fmt.Errorf("failed to undefine domain: %w", err)
	}

	// Re-create with new configuration
	config.Name = name
	return m.CreateVM(config)
}

// DestroyVM destroys and undefines a VM
func (m *Manager) DestroyVM(name string) error {
	domain, err := m.conn.LookupDomainByName(name)
	if err != nil {
		return fmt.Errorf("VM '%s' not found: %w", name, err)
	}
	defer domain.Free()

	// Check if domain is running
	state, _, err := domain.GetState()
	if err != nil {
		return fmt.Errorf("failed to get domain state: %w", err)
	}

	// Destroy if running
	if state == libvirt.DOMAIN_RUNNING {
		if err := domain.Destroy(); err != nil {
			return fmt.Errorf("failed to destroy domain: %w", err)
		}
	}

	// Undefine the domain
	if err := domain.Undefine(); err != nil {
		return fmt.Errorf("failed to undefine domain: %w", err)
	}

	return nil
}

// ListVMs lists all active VMs
func (m *Manager) ListVMs() ([]string, error) {
	domains, err := m.conn.ListAllDomains(libvirt.CONNECT_LIST_DOMAINS_ACTIVE)
	if err != nil {
		return nil, fmt.Errorf("failed to list domains: %w", err)
	}

	var names []string
	for _, domain := range domains {
		name, err := domain.GetName()
		if err != nil {
			continue
		}
		names = append(names, name)
		domain.Free()
	}

	return names, nil
}

// Helper functions

func (m *Manager) loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func (m *Manager) vmExists(name string) (bool, error) {
	_, err := m.conn.LookupDomainByName(name)
	if err != nil {
		if err.(libvirt.Error).Code == libvirt.ERR_NO_DOMAIN {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (m *Manager) createDisk(path string, sizeGB uint) error {
	// Check if disk already exists
	if _, err := os.Stat(path); err == nil {
		return nil // Disk already exists
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Create a qcow2 disk image using storage pool (more proper way)
	// For simplicity, we'll just note that the disk should be created
	// In production, you'd use libvirt storage pools or qemu-img command
	return nil
}

func (m *Manager) generateXML(config *Config) string {
	networkXML := ""
	if config.NetworkType == "bridge" && config.Bridge != "" {
		networkXML = fmt.Sprintf(`
    <interface type='bridge'>
      <source bridge='%s'/>
      <model type='virtio'/>
    </interface>`, config.Bridge)
	} else {
		networkXML = `
    <interface type='network'>
      <source network='default'/>
      <model type='virtio'/>
    </interface>`
	}

	diskXML := ""
	if config.DiskPath != "" {
		diskXML = fmt.Sprintf(`
    <disk type='file' device='disk'>
      <driver name='qemu' type='qcow2'/>
      <source file='%s'/>
      <target dev='vda' bus='virtio'/>
    </disk>`, config.DiskPath)
	}

	cdromXML := ""
	if config.ISOPath != "" {
		cdromXML = fmt.Sprintf(`
    <disk type='file' device='cdrom'>
      <driver name='qemu' type='raw'/>
      <source file='%s'/>
      <target dev='hdc' bus='ide'/>
      <readonly/>
    </disk>`, config.ISOPath)
	}

	return fmt.Sprintf(`
<domain type='kvm'>
  <name>%s</name>
  <memory unit='MiB'>%d</memory>
  <vcpu>%d</vcpu>
  <os>
    <type arch='x86_64'>hvm</type>
    <boot dev='hd'/>
    <boot dev='cdrom'/>
  </os>
  <features>
    <acpi/>
    <apic/>
  </features>
  <cpu mode='host-model'/>
  <clock offset='utc'/>
  <on_poweroff>destroy</on_poweroff>
  <on_reboot>restart</on_reboot>
  <on_crash>destroy</on_crash>
  <devices>
    <emulator>/usr/bin/qemu-system-x86_64</emulator>
    %s
    %s
    %s
    <graphics type='vnc' port='-1' listen='0.0.0.0'/>
    <console type='pty'/>
    <channel type='unix'>
      <target type='virtio' name='org.qemu.guest_agent.0'/>
    </channel>
  </devices>
</domain>`, config.Name, config.Memory, config.VCPUs, diskXML, cdromXML, networkXML)
}
