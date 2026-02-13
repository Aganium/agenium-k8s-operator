package proxy

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

const (
	SidecarImage = "ghcr.io/agenium/agent-proxy:latest"
	SidecarPort  = 9090
)

// BuildSidecarContainer returns a sidecar container for agent:// protocol routing
func BuildSidecarContainer(agentPort int32) corev1.Container {
	return corev1.Container{
		Name:  "agent-proxy",
		Image: SidecarImage,
		Ports: []corev1.ContainerPort{
			{Name: "agent-proto", ContainerPort: SidecarPort, Protocol: corev1.ProtocolTCP},
		},
		Env: []corev1.EnvVar{
			{Name: "UPSTREAM_PORT", Value: fmt.Sprintf("%d", agentPort)},
			{Name: "PROXY_PORT", Value: fmt.Sprintf("%d", SidecarPort)},
			{Name: "PROTOCOL", Value: "agent"},
		},
		ReadinessProbe: &corev1.Probe{
			ProbeHandler: corev1.ProbeHandler{
				HTTPGet: &corev1.HTTPGetAction{
					Path: "/healthz",
					Port: intPort(SidecarPort),
				},
			},
			InitialDelaySeconds: 5,
			PeriodSeconds:       10,
		},
	}
}

func intPort(port int32) intstr.IntOrString {
	return intstr.FromInt32(port)
}
