# Libvirt VM Manager

A simple Golang tool for creating, configuring, and destroying virtual machines using libvirt/KVM.

## Prerequisites

- Go 1.21 or later
- libvirt and KVM installed on your system
- libvirt development libraries (`libvirt-dev` on Ubuntu/Debian, `libvirt-devel` on RHEL/Fedora)

### Installing libvirt on Linux

**Ubuntu/Debian:**
```bash
sudo apt-get update
sudo apt-get install qemu-kvm libvirt-daemon-system libvirt-dev
sudo systemctl enable --now libvirtd
```

**RHEL/Fedora:**
```bash
sudo dnf install qemu-kvm libvirt libvirt-devel
sudo systemctl enable --now libvirtd
```

Add your user to the libvirt group:
```bash
sudo usermod -a -G libvirt $(whoami)
newgrp libvirt
```

## Installation

1. Clone the repository:
```bash
cd libvirt-vm-manager
```

2. Install dependencies:
```bash
go mod download
```

3. Build the project:
```bash
go build -o libvirt-vm-manager
```

## Usage

### Create a VM

Create a VM from a configuration file:

```bash
./libvirt-vm-manager -action create -config vm-config.yaml
```

### Configure/Update a VM

Update an existing VM's configuration:

```bash
./libvirt-vm-manager -action configure -name my-vm -config new-config.yaml
```

Note: This will shutdown the VM, update its configuration, and restart it.

### Destroy a VM

Destroy and remove a VM:

```bash
./libvirt-vm-manager -action destroy -name my-vm
```

### List VMs

List all active VMs:

```bash
./libvirt-vm-manager -action list
```

## Configuration File

Create a YAML configuration file (e.g., `vm-config.yaml`):

```yaml
name: my-test-vm
memory: 2048          # Memory in MB
vcpus: 2              # Number of virtual CPUs
disk_path: /var/lib/libvirt/images/my-test-vm.qcow2
disk_size: 20         # Disk size in GB
network_type: default # Options: default, bridge, nat
# bridge: br0         # Required if network_type is bridge
os_variant: ubuntu20.04
# iso_path: /path/to/installation.iso  # Optional: for installation
```

### Configuration Options

- `name`: VM name (required)
- `memory`: Memory in MB (required)
- `vcpus`: Number of virtual CPUs (required)
- `disk_path`: Path to the disk image (required)
- `disk_size`: Disk size in GB (required)
- `network_type`: Network configuration type (default, bridge, nat)
- `bridge`: Bridge name (required if network_type is bridge)
- `os_variant`: OS variant identifier
- `iso_path`: Path to installation ISO (optional)

## Command-Line Options

- `-action`: Action to perform (create, configure, destroy, list)
- `-config`: Path to VM configuration file (default: vm-config.yaml)
- `-name`: VM name (required for configure and destroy actions)
- `-uri`: Libvirt connection URI (default: qemu:///system)

## Examples

### Create a simple VM

```bash
cat > simple-vm.yaml <<EOF
name: ubuntu-vm
memory: 2048
vcpus: 2
disk_path: /var/lib/libvirt/images/ubuntu-vm.qcow2
disk_size: 20
network_type: default
os_variant: ubuntu22.04
EOF

./libvirt-vm-manager -action create -config simple-vm.yaml
```

### Create a VM with custom bridge network

```yaml
name: bridged-vm
memory: 4096
vcpus: 4
disk_path: /var/lib/libvirt/images/bridged-vm.qcow2
disk_size: 40
network_type: bridge
bridge: br0
os_variant: ubuntu22.04
```

### Installing from ISO

```yaml
name: install-vm
memory: 4096
vcpus: 2
disk_path: /var/lib/libvirt/images/install-vm.qcow2
disk_size: 30
network_type: default
os_variant: ubuntu22.04
iso_path: /path/to/ubuntu-22.04-server.iso
```

## Disk Creation

The tool will automatically create the disk image if it doesn't exist. For manual disk creation, you can use `qemu-img`:

```bash
qemu-img create -f qcow2 /var/lib/libvirt/images/my-vm.qcow2 20G
```

## Connecting to VMs

### VNC

VMs are configured with VNC access. Find the VNC port:

```bash
virsh vncdisplay my-vm
```

Connect using a VNC client:

```bash
vncviewer localhost:0
```

### Console

Access the serial console:

```bash
virsh console my-vm
```

## Troubleshooting

### Permission denied errors

Make sure your user is in the libvirt group:

```bash
groups | grep libvirt
```

If not, add yourself:

```bash
sudo usermod -a -G libvirt $(whoami)
newgrp libvirt
```

### Connection refused

Ensure libvirtd is running:

```bash
sudo systemctl status libvirtd
sudo systemctl start libvirtd
```

### Missing libvirt development libraries

Install the development libraries:

- Ubuntu/Debian: `sudo apt-get install libvirt-dev`
- RHEL/Fedora: `sudo dnf install libvirt-devel`

## Project Structure

```
libvirt-vm-manager/
├── main.go              # Main entry point
├── pkg/
│   └── vm/
│       ├── manager.go   # VM management logic
│       └── types.go     # Configuration types
├── go.mod               # Go module definition
├── vm-config.yaml       # Example configuration
└── README.md            # This file
```

## License

MIT

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.
