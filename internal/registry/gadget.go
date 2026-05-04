package registry

import "os/exec"

// GadgetCommands returns the command group for Inspektor Gadget operations.
func GadgetCommands() Group {
	return Group{
		Name: "Inspektor Gadget",
		Icon: "🔍",
		Commands: []Command{
			{
				Name:        "Deploy Gadget",
				Description: "Deploy Inspektor Gadget into the current cluster\nusing kubectl-gadget. Requires kubectl-gadget CLI.",
				AIHint:      "Deploying Inspektor Gadget. Explain what it does and prerequisites.",
				Params:      []Param{},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("kubectl", "gadget", "deploy")
				},
			},
			{
				Name:        "Trace TCP",
				Description: "Trace TCP connect/accept/close events across\nall pods in the cluster or a specific namespace.",
				AIHint:      "Tracing TCP events with Inspektor Gadget. Explain how to read the output.",
				Params: []Param{
					{Name: "namespace", Description: "Namespace to trace (blank=all)", Required: false},
				},
				Build: func(p map[string]string) *exec.Cmd {
					args := []string{"gadget", "trace", "tcp"}
					if ns := p["namespace"]; ns != "" {
						args = append(args, "-n", ns)
					}
					return exec.Command("kubectl", args...)
				},
			},
			{
				Name:        "Trace DNS",
				Description: "Trace DNS queries and responses across pods.\nUseful for debugging service discovery issues.",
				AIHint:      "Tracing DNS with Inspektor Gadget. Explain common DNS issues in K8s.",
				Params: []Param{
					{Name: "namespace", Description: "Namespace to trace (blank=all)", Required: false},
				},
				Build: func(p map[string]string) *exec.Cmd {
					args := []string{"gadget", "trace", "dns"}
					if ns := p["namespace"]; ns != "" {
						args = append(args, "-n", ns)
					}
					return exec.Command("kubectl", args...)
				},
			},
			{
				Name:        "Top TCP",
				Description: "Show top TCP connections by bandwidth,\nsimilar to 'top' but for network traffic.",
				AIHint:      "Showing top TCP connections. Explain bandwidth and connection metrics.",
				Params: []Param{
					{Name: "namespace", Description: "Namespace (blank=all)", Required: false},
				},
				Build: func(p map[string]string) *exec.Cmd {
					args := []string{"gadget", "top", "tcp"}
					if ns := p["namespace"]; ns != "" {
						args = append(args, "-n", ns)
					}
					return exec.Command("kubectl", args...)
				},
			},
			{
				Name:        "Snapshot Process",
				Description: "Take a snapshot of all running processes\nacross pods in the cluster.",
				AIHint:      "Snapshot of processes. Explain how to identify unexpected processes.",
				Params: []Param{
					{Name: "namespace", Description: "Namespace (blank=all)", Required: false},
				},
				Build: func(p map[string]string) *exec.Cmd {
					args := []string{"gadget", "snapshot", "process"}
					if ns := p["namespace"]; ns != "" {
						args = append(args, "-n", ns)
					}
					return exec.Command("kubectl", args...)
				},
			},
			{
				Name:        "Undeploy Gadget",
				Description: "Remove Inspektor Gadget from the cluster.",
				AIHint:      "Undeploying Inspektor Gadget. Confirm cleanup steps.",
				Params:      []Param{},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("kubectl", "gadget", "undeploy")
				},
			},
		},
	}
}
