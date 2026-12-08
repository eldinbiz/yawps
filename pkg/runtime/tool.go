package runtime

// Tool defines the lifecycle and dependency contract for a companion developer tool.
type Tool interface {
	ID() string
	DisplayName() string
	DependsOnEngine() string
	Summary(reg *Registry) ToolSummary
	Cleanup() (pathRemoved bool, envVarsRemoved bool, err error)
}
