package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/sdminonne/libvirt-vm-manager/pkg/vm"
)

func main() {
	// Command-line flags
	action := flag.String("action", "", "Action to perform: create, configure, destroy, list")
	configFile := flag.String("config", "vm-config.yaml", "Path to VM configuration file")
	vmName := flag.String("name", "", "VM name (required for configure and destroy)")
	libvirtURI := flag.String("uri", "qemu:///system", "Libvirt connection URI")

	flag.Parse()

	if *action == "" {
		fmt.Println("Usage: libvirt-vm-manager -action <create|configure|destroy|list> [options]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Initialize VM manager
	manager, err := vm.NewManager(*libvirtURI)
	if err != nil {
		log.Fatalf("Failed to initialize VM manager: %v", err)
	}
	defer manager.Close()

	switch *action {
	case "create":
		if err := manager.CreateFromConfig(*configFile); err != nil {
			log.Fatalf("Failed to create VM: %v", err)
		}
		fmt.Println("VM created successfully")

	case "configure":
		if *vmName == "" {
			log.Fatal("VM name is required for configure action")
		}
		if err := manager.ConfigureVM(*vmName, *configFile); err != nil {
			log.Fatalf("Failed to configure VM: %v", err)
		}
		fmt.Printf("VM '%s' configured successfully\n", *vmName)

	case "destroy":
		if *vmName == "" {
			log.Fatal("VM name is required for destroy action")
		}
		if err := manager.DestroyVM(*vmName); err != nil {
			log.Fatalf("Failed to destroy VM: %v", err)
		}
		fmt.Printf("VM '%s' destroyed successfully\n", *vmName)

	case "list":
		vms, err := manager.ListVMs()
		if err != nil {
			log.Fatalf("Failed to list VMs: %v", err)
		}
		fmt.Println("Active VMs:")
		for _, vmName := range vms {
			fmt.Printf("  - %s\n", vmName)
		}

	default:
		log.Fatalf("Unknown action: %s", *action)
	}
}
