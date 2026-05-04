package registry

import "os/exec"

// ToolsCommands returns the command group for installing/managing CLI tools.
func ToolsCommands() Group {
	return Group{
		Name: "Tools",
		Icon: "🧰",
		Commands: []Command{
			{
				Name:        "Install kubectl",
				Description: "Install or update kubectl via az CLI.",
				AIHint:      "Installing kubectl. Mention version compatibility with cluster.",
				Params:      []Param{},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("az", "aks", "install-cli")
				},
			},
			{
				Name:        "Install k9s",
				Description: "Install k9s terminal UI for Kubernetes\nvia Homebrew (macOS/Linux).",
				AIHint:      "Installing k9s. Explain what k9s provides over kubectl.",
				Params:      []Param{},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("brew", "install", "derailed/k9s/k9s")
				},
			},
			{
				Name:        "Install Inspektor Gadget",
				Description: "Install kubectl-gadget plugin via krew.",
				AIHint:      "Installing Inspektor Gadget CLI plugin. Explain krew and prerequisites.",
				Params:      []Param{},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("kubectl", "krew", "install", "gadget")
				},
			},
			{
				Name:        "Check az CLI",
				Description: "Verify Azure CLI is installed and show version.",
				AIHint:      "Checking Azure CLI installation.",
				Params:      []Param{},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("az", "version", "-o", "table")
				},
			},
			{
				Name:        "Check kubectl",
				Description: "Show kubectl client and server version.",
				AIHint:      "Checking kubectl version.",
				Params:      []Param{},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("kubectl", "version", "--short")
				},
			},
		},
	}
}
