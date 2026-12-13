package k8s

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestDebugContainerNamePrefix(t *testing.T) {
	tests := []struct {
		subcommand string
		want       string
	}{
		{subcommand: "cap", want: "kubectl-net-cap"},
		{subcommand: "curl", want: "kubectl-net-curl"},
		{subcommand: "openssl", want: "kubectl-net-openssl"},
		{subcommand: "kubectl-net-mysql", want: "kubectl-net-mysql"},
		{subcommand: "", want: "kubectl-net-debug"},
		{subcommand: "   ", want: "kubectl-net-debug"},
	}

	for _, tt := range tests {
		if got := DebugContainerNamePrefix(tt.subcommand); got != tt.want {
			t.Errorf("DebugContainerNamePrefix(%q) = %q, want %q", tt.subcommand, got, tt.want)
		}
	}
}

func TestBuildEphemeralSecurityContext(t *testing.T) {
	if sc := buildEphemeralSecurityContext(false); sc != nil {
		t.Fatalf("buildEphemeralSecurityContext(false) = %#v, want nil", sc)
	}

	sc := buildEphemeralSecurityContext(true)
	if sc == nil {
		t.Fatal("buildEphemeralSecurityContext(true) = nil, want non-nil")
	}
	if sc.Privileged == nil || !*sc.Privileged {
		t.Fatalf("Privileged = %v, want true", sc.Privileged)
	}
	if sc.RunAsNonRoot == nil || *sc.RunAsNonRoot {
		t.Fatalf("RunAsNonRoot = %v, want false", sc.RunAsNonRoot)
	}
	if sc.RunAsUser == nil || *sc.RunAsUser != 0 {
		t.Fatalf("RunAsUser = %v, want 0", sc.RunAsUser)
	}
	if sc.Capabilities == nil || len(sc.Capabilities.Add) != 2 ||
		sc.Capabilities.Add[0] != "NET_ADMIN" || sc.Capabilities.Add[1] != "NET_RAW" {
		t.Fatalf("Capabilities = %#v, want [NET_ADMIN NET_RAW]", sc.Capabilities)
	}
}

func TestFindReusableEphemeralContainer(t *testing.T) {
	privTrue := true
	privFalse := false
	runAsNonRootFalse := false
	rootUID := int64(0)
	nonRootUID := int64(1000)

	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			EphemeralContainers: []corev1.EphemeralContainer{
				{
					EphemeralContainerCommon: corev1.EphemeralContainerCommon{
						Name:  "kubectl-net-curl-aaa111",
						Image: "nicolaka/netshoot:latest",
						SecurityContext: &corev1.SecurityContext{
							Privileged:   &privTrue,
							RunAsNonRoot: &runAsNonRootFalse,
							RunAsUser:    &rootUID,
						},
					},
				},
				{
					EphemeralContainerCommon: corev1.EphemeralContainerCommon{
						Name:  "kubectl-net-netstat-fff666",
						Image: "nicolaka/netshoot:latest",
						SecurityContext: &corev1.SecurityContext{
							Privileged:   &privTrue,
							RunAsNonRoot: &runAsNonRootFalse,
							RunAsUser:    &rootUID,
						},
					},
				},
				{
					EphemeralContainerCommon: corev1.EphemeralContainerCommon{
						Name:  "kubectl-net-cap-old111",
						Image: "nicolaka/netshoot:latest",
						SecurityContext: &corev1.SecurityContext{
							Privileged: &privTrue,
						},
					},
				},
				{
					EphemeralContainerCommon: corev1.EphemeralContainerCommon{
						Name:  "kubectl-net-ping-uid222",
						Image: "nicolaka/netshoot:latest",
						SecurityContext: &corev1.SecurityContext{
							Privileged: &privTrue,
							RunAsUser:  &nonRootUID,
						},
					},
				},
				{
					EphemeralContainerCommon: corev1.EphemeralContainerCommon{
						Name:  "knet-debug-leg000",
						Image: "nicolaka/netshoot:latest",
						SecurityContext: &corev1.SecurityContext{
							Privileged:   &privTrue,
							RunAsNonRoot: &runAsNonRootFalse,
							RunAsUser:    &rootUID,
						},
					},
				},
				{
					EphemeralContainerCommon: corev1.EphemeralContainerCommon{
						Name:  "kubectl-net-mysql-bbb222",
						Image: "mysql:latest",
					},
				},
				{
					EphemeralContainerCommon: corev1.EphemeralContainerCommon{
						Name:  "kubectl-net-redis-ccc333",
						Image: "redis:latest",
						SecurityContext: &corev1.SecurityContext{
							Privileged: &privFalse,
						},
					},
				},
				{
					EphemeralContainerCommon: corev1.EphemeralContainerCommon{
						Name:  "kubectl-net-psql-ddd444",
						Image: "postgres:latest",
					},
				},
				{
					EphemeralContainerCommon: corev1.EphemeralContainerCommon{
						Name:  "unrelated-debug-eee555",
						Image: "mysql:latest",
					},
				},
			},
		},
		Status: corev1.PodStatus{
			EphemeralContainerStatuses: []corev1.ContainerStatus{
				{
					Name:  "kubectl-net-curl-aaa111",
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
				},
				{
					Name:  "kubectl-net-netstat-fff666",
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
				},
				{
					Name:  "kubectl-net-cap-old111",
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
				},
				{
					Name:  "kubectl-net-ping-uid222",
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
				},
				{
					Name:  "knet-debug-leg000",
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
				},
				{
					Name:  "kubectl-net-mysql-bbb222",
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
				},
				{
					Name:  "kubectl-net-redis-ccc333",
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
				},
				{
					Name:  "kubectl-net-psql-ddd444",
					State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{}},
				},
				{
					Name:  "unrelated-debug-eee555",
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
				},
			},
		},
	}

	tests := []struct {
		name              string
		namePrefix        string
		image             string
		requirePrivileged bool
		want              string
	}{
		{
			name:              "reuse matching privileged curl container",
			namePrefix:        "kubectl-net-curl",
			image:             "nicolaka/netshoot:latest",
			requirePrivileged: true,
			want:              "kubectl-net-curl-aaa111",
		},
		{
			name:              "do not reuse curl container for ping subcommand even with same image",
			namePrefix:        "kubectl-net-ping",
			image:             "nicolaka/netshoot:latest",
			requirePrivileged: true,
			want:              "",
		},
		{
			name:              "do not reuse netstat container for nc subcommand",
			namePrefix:        "kubectl-net-nc",
			image:             "nicolaka/netshoot:latest",
			requirePrivileged: true,
			want:              "",
		},
		{
			name:              "do not reuse legacy knet-debug container",
			namePrefix:        "kubectl-net-debug",
			image:             "nicolaka/netshoot:latest",
			requirePrivileged: true,
			want:              "",
		},
		{
			name:              "reuse matching non-privileged mysql container",
			namePrefix:        "kubectl-net-mysql",
			image:             "mysql:latest",
			requirePrivileged: false,
			want:              "kubectl-net-mysql-bbb222",
		},
		{
			name:              "do not reuse mysql container when requesting different image",
			namePrefix:        "kubectl-net-mysql",
			image:             "mariadb:latest",
			requirePrivileged: false,
			want:              "",
		},
		{
			name:              "do not reuse terminated psql container",
			namePrefix:        "kubectl-net-psql",
			image:             "postgres:latest",
			requirePrivileged: false,
			want:              "",
		},
		{
			name:              "do not reuse non-privileged container when privileged is required",
			namePrefix:        "kubectl-net-redis",
			image:             "redis:latest",
			requirePrivileged: true,
			want:              "",
		},
		{
			name:              "do not reuse privileged container without explicit root runAsUser",
			namePrefix:        "kubectl-net-cap",
			image:             "nicolaka/netshoot:latest",
			requirePrivileged: true,
			want:              "",
		},
		{
			name:              "do not reuse privileged container running as non-root user",
			namePrefix:        "kubectl-net-ping",
			image:             "nicolaka/netshoot:latest",
			requirePrivileged: true,
			want:              "",
		},
		{
			name:              "reuse privileged container when non-privileged is requested for same subcommand and image",
			namePrefix:        "kubectl-net-curl",
			image:             "nicolaka/netshoot:latest",
			requirePrivileged: false,
			want:              "kubectl-net-curl-aaa111",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findReusableEphemeralContainer(pod, tt.namePrefix, tt.image, tt.requirePrivileged)
			if got != tt.want {
				t.Fatalf("findReusableEphemeralContainer(%q, %q, %v) = %q, want %q", tt.namePrefix, tt.image, tt.requirePrivileged, got, tt.want)
			}
		})
	}
}
