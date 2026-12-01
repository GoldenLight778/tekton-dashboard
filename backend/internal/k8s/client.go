package k8s

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"devops-platform/internal/config"
)

var (
	ErrFakeMode        = errors.New("kubernetes mode is set to fake")
	ErrNoClusterConfig = errors.New("no valid kubernetes cluster configuration found")
)

// ClientBundle holds REST config and client instances
type ClientBundle struct {
	Mode       string
	RestConfig *rest.Config
	Clientset  *kubernetes.Clientset
	Dynamic    dynamic.Interface
	Namespace  string
}

// BuildClientBundle constructs a *ClientBundle connecting directly to Kubernetes API Server.
// By default it uses the cluster internal API Server domain (in-cluster ServiceAccount),
// and smoothly falls back to KUBECONFIG when running outside a Pod.
func BuildClientBundle(cfg config.KubernetesConfig, logger *zap.Logger) (*ClientBundle, error) {
	mode := strings.ToLower(strings.TrimSpace(cfg.Mode))
	if mode == "fake" {
		logger.Info("Kubernetes mode is 'fake', using offline simulation")
		return nil, ErrFakeMode
	}

	var restConfig *rest.Config
	var err error
	resolvedMode := "in-cluster"

	if mode == "" || mode == "in-cluster" {
		restConfig, err = rest.InClusterConfig()
		if err == nil {
			logger.Info("Connected to Kubernetes via cluster internal API server (in-cluster)")
		} else {
			// Fallback to kubeconfig when running locally outside Kubernetes Pod
			kubeconfigPath := resolveKubeconfigPath(cfg.Kubeconfig)
			if kubeconfigPath != "" {
				if _, statErr := os.Stat(kubeconfigPath); statErr == nil {
					loadingRules := &clientcmd.ClientConfigLoadingRules{ExplicitPath: kubeconfigPath}
					configOverrides := &clientcmd.ConfigOverrides{}
					if cfg.Context != "" {
						configOverrides.CurrentContext = cfg.Context
					}
					clientConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides)
					restConfig, err = clientConfig.ClientConfig()
					if err == nil {
						resolvedMode = "kubeconfig"
						logger.Info("In-cluster config unavailable locally, connected via kubeconfig", zap.String("kubeconfig", kubeconfigPath))
					}
				}
			}
			if err != nil {
				return nil, fmt.Errorf("failed to connect to kubernetes apiserver (in-cluster or kubeconfig): %w", err)
			}
		}
	} else {
		// Explicit kubeconfig mode
		kubeconfigPath := resolveKubeconfigPath(cfg.Kubeconfig)
		if _, statErr := os.Stat(kubeconfigPath); statErr != nil {
			return nil, fmt.Errorf("kubeconfig file not found at '%s': %w", kubeconfigPath, statErr)
		}
		loadingRules := &clientcmd.ClientConfigLoadingRules{ExplicitPath: kubeconfigPath}
		configOverrides := &clientcmd.ConfigOverrides{}
		if cfg.Context != "" {
			configOverrides.CurrentContext = cfg.Context
		}
		clientConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides)
		restConfig, err = clientConfig.ClientConfig()
		if err != nil {
			return nil, fmt.Errorf("failed to build kubeconfig client: %w", err)
		}
		resolvedMode = "kubeconfig"
		logger.Info("Connected to Kubernetes API server via kubeconfig", zap.String("kubeconfig", kubeconfigPath))
	}

	if cfg.Insecure {
		restConfig.Insecure = true
	}

	// High QPS & Burst to support fast auto-refresh polling and log streaming without client-side throttling
	restConfig.QPS = 200
	restConfig.Burst = 400

	clientset, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes clientset: %w", err)
	}

	dynClient, err := dynamic.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create dynamic client: %w", err)
	}

	ns := cfg.Namespace
	if ns == "" {
		ns = "default"
	}

	return &ClientBundle{
		Mode:       resolvedMode,
		RestConfig: restConfig,
		Clientset:  clientset,
		Dynamic:    dynClient,
		Namespace:  ns,
	}, nil
}

func resolveKubeconfigPath(explicit string) string {
	if explicit != "" {
		return explicit
	}
	if env := os.Getenv("KUBECONFIG"); env != "" {
		return env
	}
	home, err := os.UserHomeDir()
	if err == nil {
		return filepath.Join(home, ".kube", "config")
	}
	return ""
}
