//go:build !dev

package config

// CompileEnv defaults to "main" (Kubernetes runtime configuration) when no build tag is specified.
const CompileEnv = "main"
