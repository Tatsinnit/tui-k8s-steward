package registry

import "os/exec"

// Param describes a single input parameter for a command.
type Param struct {
	Name        string
	Description string
	Required    bool
	Default     string
	Options     []string // if non-nil, user picks from these
}

// Command is a single runnable operation (e.g. "az aks create").
type Command struct {
	Name        string
	Description string
	Params      []Param
	AIHint      string // context hint sent to AI panel
	Build       func(params map[string]string) *exec.Cmd
}

// Group is a named collection of commands (e.g. "AKS", "Gadget").
type Group struct {
	Name     string
	Icon     string
	Commands []Command
}

// Registry holds all registered command groups.
type Registry struct {
	Groups []Group
}

// New returns an empty registry.
func New() *Registry {
	return &Registry{}
}

// Register adds a command group.
func (r *Registry) Register(g Group) {
	r.Groups = append(r.Groups, g)
}
