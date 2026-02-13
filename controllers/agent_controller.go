package controllers

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	agentv1 "github.com/agenium/k8s-agenium-operator/api/v1"
	"github.com/agenium/k8s-agenium-operator/internal/health"
	"github.com/agenium/k8s-agenium-operator/internal/proxy"
	"github.com/agenium/k8s-agenium-operator/internal/registrar"
)

// AgentReconciler reconciles an Agent object
type AgentReconciler struct {
	client.Client
	Scheme    *runtime.Scheme
	Registrar *registrar.DNSRegistrar
	Checker   *health.Checker
}

// +kubebuilder:rbac:groups=agenium.io,resources=agents,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=agenium.io,resources=agents/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=agenium.io,resources=agents/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete

func (r *AgentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := log.FromContext(ctx)

	// Fetch the Agent resource
	var agent agentv1.Agent
	if err := r.Get(ctx, req.NamespacedName, &agent); err != nil {
		if errors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Handle deletion - note: requires a finalizer to be added for this to work.
	// Without a finalizer, Kubernetes may delete the resource before this runs.
	if !agent.DeletionTimestamp.IsZero() {
		log.Info("Deregistering agent from DNS", "domain", agent.Spec.Domain)
		if err := r.Registrar.Deregister(agent.Spec.Domain, agent.Spec.APIKey); err != nil {
			log.Error(err, "Failed to deregister agent")
			// Don't block deletion on DNS deregistration failure
		}
		return ctrl.Result{}, nil
	}

	// Ensure Deployment exists
	if err := r.reconcileDeployment(ctx, &agent); err != nil {
		return ctrl.Result{}, err
	}

	// Ensure Service exists
	if err := r.reconcileService(ctx, &agent); err != nil {
		return ctrl.Result{}, err
	}

	// Register with Agenium DNS
	if !agent.Status.Registered {
		endpoint := fmt.Sprintf("http://%s.%s.svc.cluster.local:%d", agent.Name, agent.Namespace, agent.Spec.Port)
		if err := r.Registrar.Register(agent.Spec.Name, agent.Spec.Domain, endpoint, agent.Spec.APIKey, agent.Spec.Capabilities); err != nil {
			log.Error(err, "Failed to register agent with DNS")
			agent.Status.Phase = agentv1.AgentPhaseFailed
			agent.Status.Message = fmt.Sprintf("DNS registration failed: %v", err)
		} else {
			agent.Status.Registered = true
			agent.Status.Phase = agentv1.AgentPhaseRegistered
			agent.Status.Message = "Agent registered successfully"
			log.Info("Agent registered with DNS", "domain", agent.Spec.Domain)
		}
	}

	// Health check
	if agent.Status.Registered {
		endpoint := fmt.Sprintf("http://%s.%s.svc.cluster.local:%d", agent.Name, agent.Namespace, agent.Spec.Port)
		healthPath := "/health"
		if agent.Spec.HealthCheck != nil && agent.Spec.HealthCheck.Path != "" {
			healthPath = agent.Spec.HealthCheck.Path
		}
		healthy := r.Checker.Check(endpoint + healthPath)
		now := metav1.Now()
		agent.Status.LastHealthCheck = &now
		if healthy {
			agent.Status.HealthStatus = "healthy"
		} else {
			agent.Status.HealthStatus = "unhealthy"
			agent.Status.Phase = agentv1.AgentPhaseUnhealthy
		}
	}

	// Update status
	if err := r.Status().Update(ctx, &agent); err != nil {
		return ctrl.Result{}, err
	}

	// Requeue for periodic health check
	requeueAfter := 30 * time.Second
	if agent.Spec.HealthCheck != nil && agent.Spec.HealthCheck.IntervalSeconds > 0 {
		requeueAfter = time.Duration(agent.Spec.HealthCheck.IntervalSeconds) * time.Second
	}

	return ctrl.Result{RequeueAfter: requeueAfter}, nil
}

func (r *AgentReconciler) reconcileDeployment(ctx context.Context, agent *agentv1.Agent) error {
	log := log.FromContext(ctx)
	depName := types.NamespacedName{Name: agent.Name, Namespace: agent.Namespace}

	var dep appsv1.Deployment
	if err := r.Get(ctx, depName, &dep); err != nil {
		if !errors.IsNotFound(err) {
			return err
		}
		// Create deployment
		dep = r.buildDeployment(agent)
		log.Info("Creating Deployment", "name", dep.Name)
		return r.Create(ctx, &dep)
	}

	// Update if needed
	replicas := int32(1)
	if agent.Spec.Replicas != nil {
		replicas = *agent.Spec.Replicas
	}
	if dep.Spec.Replicas == nil || *dep.Spec.Replicas != replicas {
		dep.Spec.Replicas = &replicas
		if err := r.Update(ctx, &dep); err != nil {
			return err
		}
	}

	agent.Status.ReadyReplicas = dep.Status.ReadyReplicas
	return nil
}

func (r *AgentReconciler) buildDeployment(agent *agentv1.Agent) appsv1.Deployment {
	replicas := int32(1)
	if agent.Spec.Replicas != nil {
		replicas = *agent.Spec.Replicas
	}

	labels := map[string]string{
		"app.kubernetes.io/name":       agent.Name,
		"app.kubernetes.io/managed-by": "agenium-operator",
		"agenium.io/domain":            agent.Spec.Domain,
	}

	containers := []corev1.Container{
		{
			Name:  "agent",
			Image: agent.Spec.Image,
			Ports: []corev1.ContainerPort{{ContainerPort: agent.Spec.Port}},
			Env:   r.buildEnvVars(agent),
		},
	}

	// Inject sidecar proxy if enabled
	if agent.Spec.SidecarProxy {
		containers = append(containers, proxy.BuildSidecarContainer(agent.Spec.Port))
	}

	return appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      agent.Name,
			Namespace: agent.Namespace,
			Labels:    labels,
			OwnerReferences: []metav1.OwnerReference{
				*metav1.NewControllerRef(agent, agentv1.SchemeGroupVersion.WithKind("Agent")),
			},
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &replicas,
			Selector: &metav1.LabelSelector{MatchLabels: labels},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec:       corev1.PodSpec{Containers: containers},
			},
		},
	}
}

func (r *AgentReconciler) buildEnvVars(agent *agentv1.Agent) []corev1.EnvVar {
	envs := []corev1.EnvVar{
		{Name: "AGENT_NAME", Value: agent.Spec.Name},
		{Name: "AGENT_DOMAIN", Value: agent.Spec.Domain},
		{Name: "AGENT_DNS_URL", Value: agent.Spec.DNSUrl},
		{Name: "AGENT_PORT", Value: fmt.Sprintf("%d", agent.Spec.Port)},
	}
	for _, e := range agent.Spec.Env {
		ev := corev1.EnvVar{Name: e.Name, Value: e.Value}
		if e.ValueFrom != nil {
			ev.ValueFrom = &corev1.EnvVarSource{}
			if e.ValueFrom.SecretKeyRef != nil {
				ev.ValueFrom.SecretKeyRef = &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: e.ValueFrom.SecretKeyRef.Name},
					Key:                  e.ValueFrom.SecretKeyRef.Key,
				}
			}
			if e.ValueFrom.ConfigMapKeyRef != nil {
				ev.ValueFrom.ConfigMapKeyRef = &corev1.ConfigMapKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: e.ValueFrom.ConfigMapKeyRef.Name},
					Key:                  e.ValueFrom.ConfigMapKeyRef.Key,
				}
			}
		}
		envs = append(envs, ev)
	}
	return envs
}

func (r *AgentReconciler) reconcileService(ctx context.Context, agent *agentv1.Agent) error {
	log := log.FromContext(ctx)
	svcName := types.NamespacedName{Name: agent.Name, Namespace: agent.Namespace}

	var svc corev1.Service
	if err := r.Get(ctx, svcName, &svc); err != nil {
		if !errors.IsNotFound(err) {
			return err
		}
		svc = corev1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Name:      agent.Name,
				Namespace: agent.Namespace,
				OwnerReferences: []metav1.OwnerReference{
					*metav1.NewControllerRef(agent, agentv1.SchemeGroupVersion.WithKind("Agent")),
				},
			},
			Spec: corev1.ServiceSpec{
				Selector: map[string]string{"app.kubernetes.io/name": agent.Name},
				Ports: []corev1.ServicePort{
					{Port: agent.Spec.Port, TargetPort: intstr.FromInt(int(agent.Spec.Port))},
				},
			},
		}
		log.Info("Creating Service", "name", svc.Name)
		return r.Create(ctx, &svc)
	}
	return nil
}

func (r *AgentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&agentv1.Agent{}).
		Owns(&appsv1.Deployment{}).
		Owns(&corev1.Service{}).
		Complete(r)
}
