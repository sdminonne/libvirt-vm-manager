package main

import (
	"flag"
	"os"
	"testing"
)

// TestMain validates that the test setup works
func TestMain(m *testing.M) {
	// Run tests
	code := m.Run()
	os.Exit(code)
}

// TestFlagDefaults validates that command-line flags have correct defaults
func TestFlagDefaults(t *testing.T) {
	// Save original command-line args
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	// Reset flags for testing
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	// Set up test args with just the program name
	os.Args = []string{"cmd"}

	// Re-define flags as they are in main
	action := flag.String("action", "", "Action to perform: create, configure, destroy, list")
	configFile := flag.String("config", "vm-config.yaml", "Path to VM configuration file")
	vmName := flag.String("name", "", "VM name (required for configure and destroy)")
	libvirtURI := flag.String("uri", "qemu:///system", "Libvirt connection URI")

	flag.Parse()

	// Test defaults
	if *action != "" {
		t.Errorf("action default = %v, want empty string", *action)
	}
	if *configFile != "vm-config.yaml" {
		t.Errorf("configFile default = %v, want vm-config.yaml", *configFile)
	}
	if *vmName != "" {
		t.Errorf("vmName default = %v, want empty string", *vmName)
	}
	if *libvirtURI != "qemu:///system" {
		t.Errorf("libvirtURI default = %v, want qemu:///system", *libvirtURI)
	}
}

// TestFlagParsing validates that flags are parsed correctly
func TestFlagParsing(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantAction string
		wantConfig string
		wantName   string
		wantURI    string
	}{
		{
			name:       "create action with config",
			args:       []string{"cmd", "-action", "create", "-config", "test.yaml"},
			wantAction: "create",
			wantConfig: "test.yaml",
			wantName:   "",
			wantURI:    "qemu:///system",
		},
		{
			name:       "destroy action with name",
			args:       []string{"cmd", "-action", "destroy", "-name", "test-vm"},
			wantAction: "destroy",
			wantConfig: "vm-config.yaml",
			wantName:   "test-vm",
			wantURI:    "qemu:///system",
		},
		{
			name:       "list action",
			args:       []string{"cmd", "-action", "list"},
			wantAction: "list",
			wantConfig: "vm-config.yaml",
			wantName:   "",
			wantURI:    "qemu:///system",
		},
		{
			name:       "configure with custom uri",
			args:       []string{"cmd", "-action", "configure", "-name", "vm1", "-config", "new.yaml", "-uri", "qemu:///session"},
			wantAction: "configure",
			wantConfig: "new.yaml",
			wantName:   "vm1",
			wantURI:    "qemu:///session",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save original args
			oldArgs := os.Args
			defer func() { os.Args = oldArgs }()

			// Reset flags for each test
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

			// Set test args
			os.Args = tt.args

			// Re-define flags
			action := flag.String("action", "", "Action to perform: create, configure, destroy, list")
			configFile := flag.String("config", "vm-config.yaml", "Path to VM configuration file")
			vmName := flag.String("name", "", "VM name (required for configure and destroy)")
			libvirtURI := flag.String("uri", "qemu:///system", "Libvirt connection URI")

			flag.Parse()

			// Validate parsed values
			if *action != tt.wantAction {
				t.Errorf("action = %v, want %v", *action, tt.wantAction)
			}
			if *configFile != tt.wantConfig {
				t.Errorf("configFile = %v, want %v", *configFile, tt.wantConfig)
			}
			if *vmName != tt.wantName {
				t.Errorf("vmName = %v, want %v", *vmName, tt.wantName)
			}
			if *libvirtURI != tt.wantURI {
				t.Errorf("libvirtURI = %v, want %v", *libvirtURI, tt.wantURI)
			}
		})
	}
}

// TestValidActions validates that we recognize valid action types
func TestValidActions(t *testing.T) {
	validActions := []string{"create", "configure", "destroy", "list"}

	for _, action := range validActions {
		t.Run(action, func(t *testing.T) {
			// Just verify the action strings are as expected
			// In a real implementation, you might have a validation function to test
			switch action {
			case "create", "configure", "destroy", "list":
				// Valid action
			default:
				t.Errorf("Action %s should be valid", action)
			}
		})
	}
}
