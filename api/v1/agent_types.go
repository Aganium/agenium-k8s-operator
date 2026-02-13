package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// AgentSpec defines the desired state of an Agent
type AgentSpec struct {
	// Name is the agent's display name
	Name string `json:"name"`

	// Domain is the agent:// domain (e.g., myagent.agenium.net)
	Domain string `json:"domain"`

	// APIKey is the dom_<64hex> registration key
	APIKey string `json:"apiKey"`

	// DNSUrl is the Agenium DNS server URL
	// +kubebuilder:default="http://185.204.169.26:3000"
	DNSUrl string `json:"dnsUrl,omitempty"`

	// Endpoint is the agent's HTTP endpoint
	Endpoint string `json:"endpoint"`

	// Capabilities lists the agent's capabilities
	Capabilities []string `json:"capabilities,omitempty"`

	// Image is the container image for the agent
	Image string `json:"image"`

	// Replicas is the desired number of replicas
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=0
	Replicas *int32 `json:"replicas,omitempty"`

	// Port is the container port
	// +kubebuilder:default=8080
	Port int32 `json:"port,omitempty"`

	// Env is additional environment variables
	Env []EnvVar `json:"env,omitempty"`

	// SidecarProxy enables the agent:// routing sidecar
	// +kubebuilder:default=false
	SidecarProxy bool `json:"sidecarProxy,omitempty"`

	// HealthCheck configures health monitoring
	HealthCheck *HealthCheckSpec `json:"healthCheck,omitempty"`

	// Resources defines resource limits
	Resources *ResourceSpec `json:"resources,omitempty"`

	// AutoScale configures horizontal pod autoscaling
	AutoScale *AutoScaleSpec `json:"autoScale,omitempty"`
}

type EnvVar struct {
	Name  string `json:"name"`
	Value string `json:"value,omitempty"`
	// ValueFrom references a secret or configmap
	ValueFrom *EnvVarSource `json:"valueFrom,omitempty"`
}

type EnvVarSource struct {
	SecretKeyRef *KeyRef `json:"secretKeyRef,omitempty"`
	ConfigMapKeyRef *KeyRef `json:"configMapKeyRef,omitempty"`
}

type KeyRef struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}

type HealthCheckSpec struct {
	// Path is the HTTP health check path
	// +kubebuilder:default="/health"
	Path string `json:"path,omitempty"`

	// IntervalSeconds between health checks
	// +kubebuilder:default=30
	IntervalSeconds int32 `json:"intervalSeconds,omitempty"`

	// TimeoutSeconds for each health check
	// +kubebuilder:default=5
	TimeoutSeconds int32 `json:"timeoutSeconds,omitempty"`

	// FailureThreshold before marking unhealthy
	// +kubebuilder:default=3
	FailureThreshold int32 `json:"failureThreshold,omitempty"`
}

type ResourceSpec struct {
	CPURequest    string `json:"cpuRequest,omitempty"`
	CPULimit      string `json:"cpuLimit,omitempty"`
	MemoryRequest string `json:"memoryRequest,omitempty"`
	MemoryLimit   string `json:"memoryLimit,omitempty"`
}

type AutoScaleSpec struct {
	// MinReplicas is the minimum number of replicas
	// +kubebuilder:default=1
	MinReplicas int32 `json:"minReplicas,omitempty"`

	// MaxReplicas is the maximum number of replicas
	// +kubebuilder:default=10
	MaxReplicas int32 `json:"maxReplicas,omitempty"`

	// TargetCPUUtilization percentage
	// +kubebuilder:default=70
	TargetCPUUtilization int32 `json:"targetCPUUtilization,omitempty"`

	// TargetMessageRate is messages/sec threshold for scaling
	TargetMessageRate *int32 `json:"targetMessageRate,omitempty"`
}

// AgentStatus defines the observed state of Agent
type AgentStatus struct {
	// Phase is the current lifecycle phase
	Phase AgentPhase `json:"phase,omitempty"`

	// Registered indicates if the agent is registered with DNS
	Registered bool `json:"registered,omitempty"`

	// ReadyReplicas is the number of ready pods
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// LastHealthCheck is the timestamp of the last health check
	LastHealthCheck *metav1.Time `json:"lastHealthCheck,omitempty"`

	// HealthStatus is the result of the last health check
	HealthStatus string `json:"healthStatus,omitempty"`

	// Conditions represent the latest observations
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// Message provides additional status info
	Message string `json:"message,omitempty"`
}

// +kubebuilder:validation:Enum=Pending;Running;Registered;Unhealthy;Failed
type AgentPhase string

const (
	AgentPhasePending    AgentPhase = "Pending"
	AgentPhaseRunning    AgentPhase = "Running"
	AgentPhaseRegistered AgentPhase = "Registered"
	AgentPhaseUnhealthy  AgentPhase = "Unhealthy"
	AgentPhaseFailed     AgentPhase = "Failed"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Domain",type=string,JSONPath=`.spec.domain`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="Registered",type=boolean,JSONPath=`.status.registered`
// +kubebuilder:printcolumn:name="Ready",type=integer,JSONPath=`.status.readyReplicas`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// Agent is the Schema for the agents API
type Agent struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   AgentSpec   `json:"spec,omitempty"`
	Status AgentStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// AgentList contains a list of Agent
type AgentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Agent `json:"items"`
}
