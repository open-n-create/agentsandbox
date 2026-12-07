package main

import "testing"

func TestValidatePolicyAcceptsSupportedValues(t *testing.T) {
	policy := Policy{
		Name:           "test",
		NetworkMode:    "deny",
		FilesystemMode: "read-only",
		MaxProcesses:   4,
	}
	if err := validatePolicy(policy); err != nil {
		t.Fatalf("expected policy to be valid, got %v", err)
	}
}

func TestValidatePolicyRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name   string
		policy Policy
	}{
		{"missing name", Policy{NetworkMode: "deny", FilesystemMode: "read-only", MaxProcesses: 4}},
		{"unsupported network mode", Policy{Name: "test", NetworkMode: "unrestricted", FilesystemMode: "read-only", MaxProcesses: 4}},
		{"unsupported filesystem mode", Policy{Name: "test", NetworkMode: "deny", FilesystemMode: "write-anywhere", MaxProcesses: 4}},
		{"non-positive process limit", Policy{Name: "test", NetworkMode: "deny", FilesystemMode: "read-only", MaxProcesses: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validatePolicy(tt.policy); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
