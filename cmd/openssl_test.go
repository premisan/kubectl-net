package cmd

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestParseOpensslArgs(t *testing.T) {
	defaults := commonFlags{
		debugImage: "nicolaka/netshoot:latest",
	}

	tests := []struct {
		name          string
		rawArgs       []string
		wantPod       string
		wantNS        string
		wantContainer string
		wantImage     string
		wantArgs      []string
		wantHelp      bool
		expectError   bool
		errContains   string
	}{
		{
			name:      "basic s_client connect",
			rawArgs:   []string{"my-pod", "s_client", "-connect", "example.com:443"},
			wantPod:   "my-pod",
			wantImage: "nicolaka/netshoot:latest",
			wantArgs:  []string{"s_client", "-connect", "example.com:443"},
		},
		{
			name:          "global flags before POD_NAME and s_client flags after POD_NAME",
			rawArgs:       []string{"-n", "prod", "-c", "app", "--image", "custom/netshoot:latest", "my-pod", "s_client", "-connect", "api.internal:443", "-servername", "api.example.com", "-showcerts", "-verify", "5"},
			wantPod:       "my-pod",
			wantNS:        "prod",
			wantContainer: "app",
			wantImage:     "custom/netshoot:latest",
			wantArgs:      []string{"s_client", "-connect", "api.internal:443", "-servername", "api.example.com", "-showcerts", "-verify", "5"},
		},
		{
			name:      "conflicting flags after POD_NAME are passed verbatim to openssl",
			rawArgs:   []string{"my-pod", "s_client", "-connect", "example.com:443", "-h", "-v", "-c", "-n"},
			wantPod:   "my-pod",
			wantImage: "nicolaka/netshoot:latest",
			wantArgs:  []string{"s_client", "-connect", "example.com:443", "-h", "-v", "-c", "-n"},
		},
		{
			name:      "openssl version subcommand",
			rawArgs:   []string{"my-pod", "version"},
			wantPod:   "my-pod",
			wantImage: "nicolaka/netshoot:latest",
			wantArgs:  []string{"version"},
		},
		{
			name:     "no args shows help",
			rawArgs:  []string{},
			wantHelp: true,
		},
		{
			name:     "-h before POD_NAME shows help",
			rawArgs:  []string{"-h"},
			wantHelp: true,
		},
		{
			name:        "missing openssl arguments after POD_NAME returns error",
			rawArgs:     []string{"my-pod"},
			expectError: true,
			errContains: "openssl subcommand or arguments are required",
		},
		{
			name:        "openssl flag before POD_NAME is rejected",
			rawArgs:     []string{"-connect", "example.com:443", "my-pod"},
			expectError: true,
			errContains: "before POD_NAME",
		},
		{
			name:        "missing POD_NAME after global flags returns error",
			rawArgs:     []string{"-n", "prod"},
			expectError: true,
			errContains: "target pod name is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, showHelp, err := parseOpensslArgs(tt.rawArgs, defaults)
			if tt.expectError {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.errContains)
				}
				if tt.errContains != "" && !strings.Contains(err.Error(), tt.errContains) {
					t.Fatalf("expected error containing %q, got %q", tt.errContains, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if showHelp != tt.wantHelp {
				t.Fatalf("showHelp = %v, want %v", showHelp, tt.wantHelp)
			}
			if tt.wantHelp {
				return
			}
			if got.podName != tt.wantPod {
				t.Fatalf("podName = %q, want %q", got.podName, tt.wantPod)
			}
			if got.flags.namespace != tt.wantNS {
				t.Fatalf("namespace = %q, want %q", got.flags.namespace, tt.wantNS)
			}
			if got.flags.containerName != tt.wantContainer {
				t.Fatalf("containerName = %q, want %q", got.flags.containerName, tt.wantContainer)
			}
			if img := got.flags.resolveDebugImage("nicolaka/netshoot:latest"); img != tt.wantImage {
				t.Fatalf("resolved image = %q, want %q", img, tt.wantImage)
			}
			if !reflect.DeepEqual(got.opensslArgs, tt.wantArgs) {
				t.Fatalf("opensslArgs = %#v, want %#v", got.opensslArgs, tt.wantArgs)
			}
		})
	}
}

func TestOpensslCmdHelp(t *testing.T) {
	buf := new(bytes.Buffer)
	RootCmd.SetOut(buf)
	RootCmd.SetErr(buf)
	RootCmd.SetArgs([]string{"openssl", "--help"})

	if err := RootCmd.Execute(); err != nil {
		t.Fatalf("unexpected error executing openssl --help: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "openssl") || !strings.Contains(out, "s_client -connect") {
		t.Fatalf("expected openssl usage and s_client examples in help output, got: %s", out)
	}
}
