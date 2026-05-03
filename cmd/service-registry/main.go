package main

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/liqcui/cogninexus/pkg/registry"
)

const registryFile = "configs/services.yaml"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	reg, err := registry.LoadRegistry(registryFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load registry: %v\n", err)
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "list":
		listServices(reg)
	case "check":
		checkPorts(reg)
	case "validate":
		validateRegistry(reg)
	case "find":
		if len(os.Args) < 3 {
			fmt.Println("Usage: service-registry find <name|port>")
			os.Exit(1)
		}
		findService(reg, os.Args[2])
	case "active":
		listActiveServices(reg)
	case "conflicts":
		checkConflicts(reg)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("CogniNexus Service Registry Management Tool")
	fmt.Println()
	fmt.Println("Usage: service-registry <command> [args]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  list       - List all registered services")
	fmt.Println("  active     - List only active services")
	fmt.Println("  check      - Check which ports are currently in use")
	fmt.Println("  validate   - Validate registry for conflicts")
	fmt.Println("  conflicts  - Check for port conflicts with running processes")
	fmt.Println("  find <name|port> - Find service by name or port")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  service-registry list")
	fmt.Println("  service-registry find 8080")
	fmt.Println("  service-registry check")
}

func listServices(reg *registry.ServiceRegistry) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PORT\tNAME\tSTATUS\tPROTOCOL\tDESCRIPTION")
	fmt.Fprintln(w, "----\t----\t------\t--------\t-----------")

	for _, port := range reg.GetSortedPorts() {
		service := reg.GetServiceByPort(port)
		status := getStatusIcon(service.Status)
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n",
			port, service.Name, status, service.Protocol, service.Description)
	}

	w.Flush()
	fmt.Printf("\nTotal: %d services, %d active\n",
		len(reg.GetAllServices()), len(reg.GetActiveServices()))
}

func listActiveServices(reg *registry.ServiceRegistry) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PORT\tNAME\tCOMMAND\tHEALTH CHECK")
	fmt.Fprintln(w, "----\t----\t-------\t------------")

	for _, service := range reg.GetActiveServices() {
		cmd := service.Command
		if cmd == "" {
			cmd = "-"
		}
		health := service.HealthCheck
		if health == "" {
			health = "-"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n",
			service.Port, service.Name, truncate(cmd, 40), health)
	}

	w.Flush()
}

func checkPorts(reg *registry.ServiceRegistry) {
	fmt.Println("Checking port usage...")
	fmt.Println()

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PORT\tSERVICE\tSTATUS\tPROCESS")
	fmt.Fprintln(w, "----\t-------\t------\t-------")

	for _, port := range reg.GetSortedPorts() {
		service := reg.GetServiceByPort(port)
		if service.Status != "active" {
			continue
		}

		// Check if port is in use
		cmd := exec.Command("lsof", "-ti:"+strconv.Itoa(port))
		output, err := cmd.Output()

		status := "🔴 Free"
		process := "-"

		if err == nil && len(output) > 0 {
			status = "🟢 In Use"
			pid := strings.TrimSpace(string(output))

			// Get process name
			psCmd := exec.Command("ps", "-p", pid, "-o", "comm=")
			if psOutput, err := psCmd.Output(); err == nil {
				process = strings.TrimSpace(string(psOutput))
			}
		}

		fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", port, service.Name, status, process)
	}

	w.Flush()
}

func validateRegistry(reg *registry.ServiceRegistry) {
	errors := reg.ValidateRegistry()

	if len(errors) == 0 {
		fmt.Println("✅ Registry validation passed - no issues found")
		return
	}

	fmt.Println("❌ Registry validation failed:")
	fmt.Println()
	for _, err := range errors {
		fmt.Printf("  - %s\n", err)
	}
	os.Exit(1)
}

func findService(reg *registry.ServiceRegistry, query string) {
	// Try as port number first
	if port, err := strconv.Atoi(query); err == nil {
		if service := reg.GetServiceByPort(port); service != nil {
			printServiceDetails(service)
			return
		}
	}

	// Try as service name
	if service := reg.GetServiceByName(query); service != nil {
		printServiceDetails(service)
		return
	}

	fmt.Printf("Service not found: %s\n", query)
	os.Exit(1)
}

func checkConflicts(reg *registry.ServiceRegistry) {
	fmt.Println("Checking for port conflicts...")
	fmt.Println()

	conflicts := false
	portMap := reg.GetPortMap()

	for port, serviceName := range portMap {
		cmd := exec.Command("lsof", "-ti:"+strconv.Itoa(port))
		output, err := cmd.Output()

		if err == nil && len(output) > 0 {
			pid := strings.TrimSpace(string(output))

			// Get process details
			psCmd := exec.Command("ps", "-p", pid, "-o", "comm=,args=")
			if psOutput, err := psCmd.Output(); err == nil {
				process := strings.TrimSpace(string(psOutput))

				// Check if it's the expected service
				if !strings.Contains(process, serviceName) {
					fmt.Printf("⚠️  Port %d conflict:\n", port)
					fmt.Printf("   Expected: %s\n", serviceName)
					fmt.Printf("   Found:    %s (PID: %s)\n", process, pid)
					fmt.Println()
					conflicts = true
				}
			}
		}
	}

	if !conflicts {
		fmt.Println("✅ No port conflicts detected")
	}
}

func printServiceDetails(service *registry.ServiceInfo) {
	fmt.Printf("Service: %s\n", service.Name)
	fmt.Printf("Port: %d\n", service.Port)
	fmt.Printf("Protocol: %s\n", service.Protocol)
	fmt.Printf("Status: %s\n", getStatusIcon(service.Status))
	fmt.Printf("Description: %s\n", service.Description)

	if service.Command != "" {
		fmt.Printf("Command: %s\n", service.Command)
	}
	if service.ConfigFile != "" {
		fmt.Printf("Config: %s\n", service.ConfigFile)
	}
	if service.HealthCheck != "" {
		fmt.Printf("Health Check: %s\n", service.HealthCheck)
	}
	if len(service.Routes) > 0 {
		fmt.Println("Routes:")
		for _, route := range service.Routes {
			fmt.Printf("  - %s: %s\n", route.Path, route.Description)
			if route.ProxyTo != "" {
				fmt.Printf("    Proxy to: %s\n", route.ProxyTo)
			}
		}
	}
}

func getStatusIcon(status string) string {
	switch status {
	case "active":
		return "✅ Active"
	case "planned":
		return "📋 Planned"
	case "optional":
		return "⚙️  Optional"
	default:
		return "❓ " + status
	}
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
