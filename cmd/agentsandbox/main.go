package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

type Policy struct {
	Name           string `json:"name"`
	NetworkMode    string `json:"network_mode"`
	FilesystemMode string `json:"filesystem_mode"`
	MaxProcesses   int    `json:"max_processes"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "agentsandbox:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stderr)
		return errors.New("a command is required")
	}

	switch args[0] {
	case "version":
		if len(args) != 1 {
			return errors.New("version takes no arguments")
		}
		fmt.Fprintln(stdout, "agentsandbox dev")
		return nil
	case "policy-check":
		if len(args) != 2 {
			return errors.New("usage: agentsandbox policy-check <file>")
		}
		policy, err := loadPolicy(args[1])
		if err != nil {
			return err
		}
		if err := validatePolicy(policy); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Policy %q is valid. Validation does not enforce it.\n", policy.Name)
		return nil
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func loadPolicy(path string) (Policy, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Policy{}, fmt.Errorf("read policy: %w", err)
	}

	var policy Policy
	if err := json.Unmarshal(data, &policy); err != nil {
		return Policy{}, fmt.Errorf("parse policy JSON: %w", err)
	}
	return policy, nil
}

func validatePolicy(policy Policy) error {
	if policy.Name == "" {
		return errors.New("policy name must not be empty")
	}
	if policy.NetworkMode != "deny" && policy.NetworkMode != "allowlist" {
		return errors.New("network_mode must be deny or allowlist")
	}
	if policy.FilesystemMode != "read-only" && policy.FilesystemMode != "workspace" {
		return errors.New("filesystem_mode must be read-only or workspace")
	}
	if policy.MaxProcesses < 1 {
		return errors.New("max_processes must be greater than zero")
	}
	return nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "AgentSandbox")
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  agentsandbox version")
	fmt.Fprintln(w, "  agentsandbox policy-check <file>")
	fmt.Fprintln(w, "  agentsandbox help")
}
