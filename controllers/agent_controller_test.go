package controllers

import (
	"testing"

	agentv1 "github.com/agenium/k8s-agenium-operator/api/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestBuildDeployment(t *testing.T) {
	replicas := int32(2)
	agent := &agentv1.Agent{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-agent",
			Namespace: "default",
		},
		Spec: agentv1.AgentSpec{
			Name:         "test",
			Domain:       "test.agenium.net",
			APIKey:       "dom_test123",
			Image:        "myagent:latest",
			Port:         8080,
			Replicas:     &replicas,
			Capabilities: []string{"chat", "search"},
		},
	}

	r := &AgentReconciler{}
	dep := r.buildDeployment(agent)

	if dep.Name != "test-agent" {
		t.Errorf("expected deployment name 'test-agent', got '%s'", dep.Name)
	}
	if *dep.Spec.Replicas != 2 {
		t.Errorf("expected 2 replicas, got %d", *dep.Spec.Replicas)
	}
	if len(dep.Spec.Template.Spec.Containers) != 1 {
		t.Errorf("expected 1 container, got %d", len(dep.Spec.Template.Spec.Containers))
	}
	if dep.Spec.Template.Spec.Containers[0].Image != "myagent:latest" {
		t.Errorf("wrong image")
	}
}

func TestBuildDeploymentWithSidecar(t *testing.T) {
	agent := &agentv1.Agent{
		ObjectMeta: metav1.ObjectMeta{Name: "sidecar-agent", Namespace: "default"},
		Spec: agentv1.AgentSpec{
			Name:         "sidecar",
			Domain:       "sidecar.agenium.net",
			APIKey:       "dom_test",
			Image:        "myagent:latest",
			Port:         8080,
			SidecarProxy: true,
		},
	}

	r := &AgentReconciler{}
	dep := r.buildDeployment(agent)

	if len(dep.Spec.Template.Spec.Containers) != 2 {
		t.Errorf("expected 2 containers (agent + sidecar), got %d", len(dep.Spec.Template.Spec.Containers))
	}
}

func TestBuildEnvVars(t *testing.T) {
	agent := &agentv1.Agent{
		Spec: agentv1.AgentSpec{
			Name:   "test",
			Domain: "test.agenium.net",
			DNSUrl: "http://185.204.169.26:3000",
			Port:   8080,
			Env: []agentv1.EnvVar{
				{Name: "CUSTOM_VAR", Value: "custom_value"},
			},
		},
	}

	r := &AgentReconciler{}
	envs := r.buildEnvVars(agent)

	if len(envs) != 5 { // 4 default + 1 custom
		t.Errorf("expected 5 env vars, got %d", len(envs))
	}
}
