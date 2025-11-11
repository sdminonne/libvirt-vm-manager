# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

libvirt-vm-manager is a Go CLI tool for managing KVM/libvirt virtual machines. It provides simple operations to create, configure, destroy, and list VMs using YAML configuration files.

## Build and Development Commands

### Building
```bash
make build              # Build binary as 'libvirt-vm-manager'
go build -o libvirt-vm-manager .  # Alternative direct build
```

### Testing
```bash
make test               # Run all tests with verbose output
go test -v ./...        # Alternative direct test command
```

### Code Quality
```bash
make fmt                # Format all Go code
make vet                # Run go vet for static analysis
make all                # Run deps, fmt, vet, and build in sequence
```

### Dependencies
```bash
make deps               # Download and tidy dependencies
go mod download         # Download dependencies only
```

### Running
```bash
make run                # Build and run with default action (list)
./libvirt-vm-manager -action list  # List active VMs
./libvirt-vm-manager -action create -config vm-config.yaml  # Create VM
./libvirt-vm-manager -action destroy -name <vm-name>  # Destroy VM
```

## Architecture

### Package Structure

- **main.go**: Entry point handling CLI argument parsing and action dispatch
- **pkg/vm/manager.go**: Core VM lifecycle management and libvirt interaction
- **pkg/vm/types.go**: Configuration data structures

### Key Components

**Manager** (pkg/vm/manager.go)
- Wraps libvirt.Connect to manage the connection lifecycle
- Primary methods: CreateVM, ConfigureVM, DestroyVM, ListVMs
- Uses XML generation (generateXML) to build libvirt domain definitions
- Handles VM state transitions (shutdown before reconfigure, destroy before undefine)

**Config** (pkg/vm/types.go)
- Loaded from YAML files using gopkg.in/yaml.v3
- Defines VM resources (memory, vCPUs), storage (disk path/size), and networking
- CloudInit support is defined but not fully implemented

### VM Creation Flow

1. Load YAML config via loadConfig (pkg/vm/manager.go:168)
2. Check VM doesn't already exist via vmExists (pkg/vm/manager.go:182)
3. Create disk image if needed via createDisk (pkg/vm/manager.go:193)
   - Note: Current implementation doesn't actually create the disk, expects manual qemu-img creation or pre-existing disk
4. Generate XML domain definition via generateXML (pkg/vm/manager.go:211)
5. Define domain using libvirt API (DomainDefineXML)
6. Start domain using domain.Create()

### XML Generation

The generateXML function (pkg/vm/manager.go:211) builds libvirt domain XML with:
- Network: Either bridge (if Bridge is specified) or default network with virtio model
- Disk: qcow2 format, virtio bus, at /dev/vda
- CD-ROM: Optional ISO attachment for installation
- Graphics: VNC on auto-assigned port listening on 0.0.0.0
- Console: PTY for serial console access
- Guest agent channel for QEMU guest agent communication

### Libvirt Connection

- Default URI: "qemu:///system" (requires libvirt group membership or root)
- Connection established in NewManager (pkg/vm/manager.go:18)
- Must be closed via defer manager.Close() in main

## Dependencies

- **libvirt.org/go/libvirt**: Official Go bindings for libvirt C library
- **gopkg.in/yaml.v3**: YAML parsing for configuration files

Requires libvirt C development libraries installed on the system.

## Important Implementation Details

### Disk Creation Limitation
The createDisk function (pkg/vm/manager.go:193) only creates the directory structure but doesn't actually create the qcow2 disk image. Users must manually create disks with:
```bash
qemu-img create -f qcow2 <disk_path> <size>G
```

### Configure Action Behavior
ConfigureVM (pkg/vm/manager.go:80) is destructive:
1. Shuts down running VM
2. Undefines the domain
3. Recreates from scratch with new config
4. Does not preserve the VM's disk data (only reconfigures the domain definition)

### Error Handling
- Libvirt errors are type-asserted to libvirt.Error to check error codes (see vmExists at pkg/vm/manager.go:185)
- ERR_NO_DOMAIN indicates VM doesn't exist

## Testing Considerations

- Tests require libvirt daemon running
- May need mock libvirt connections to avoid requiring system-level libvirt access
- No existing test files in the repository
