package registry

import "os/exec"

// AKSCommands returns the command group for AZ CLI AKS operations.
func AKSCommands() Group {
	return Group{
		Name: "AKS",
		Icon: "☸",
		Commands: []Command{
			{
				Name:        "Create Cluster",
				Description: "Create a new managed Kubernetes cluster.\n\nThis provisions a fully managed AKS cluster with the specified\nnode count and VM size. The cluster will be created in the\ngiven resource group and location.",
				AIHint:      "Creating an AKS cluster. Suggest best practices for node pools, networking, and availability zones.",
				Params: []Param{
					{Name: "resource-group", Description: "Resource group name", Required: true},
					{Name: "name", Description: "Cluster name", Required: true},
					{Name: "node-count", Description: "Number of nodes", Required: false, Default: "3"},
					{Name: "node-vm-size", Description: "VM size for nodes", Required: false, Default: "Standard_DS2_v2"},
					{Name: "location", Description: "Azure region", Required: false, Default: "eastus"},
					{Name: "kubernetes-version", Description: "K8s version (blank=latest)", Required: false},
				},
				Build: func(p map[string]string) *exec.Cmd {
					args := []string{"aks", "create",
						"--resource-group", p["resource-group"],
						"--name", p["name"],
						"--node-count", withDefault(p["node-count"], "3"),
						"--node-vm-size", withDefault(p["node-vm-size"], "Standard_DS2_v2"),
						"--location", withDefault(p["location"], "eastus"),
						"--generate-ssh-keys",
					}
					if v := p["kubernetes-version"]; v != "" {
						args = append(args, "--kubernetes-version", v)
					}
					return exec.Command("az", args...)
				},
			},
			{
				Name:        "List Clusters",
				Description: "List all AKS clusters in a resource group,\nor across the entire subscription if no group is specified.",
				AIHint:      "Listing AKS clusters. Suggest how to filter or format output.",
				Params: []Param{
					{Name: "resource-group", Description: "Resource group (blank=all)", Required: false},
				},
				Build: func(p map[string]string) *exec.Cmd {
					args := []string{"aks", "list", "-o", "table"}
					if rg := p["resource-group"]; rg != "" {
						args = append(args, "--resource-group", rg)
					}
					return exec.Command("az", args...)
				},
			},
			{
				Name:        "Get Credentials",
				Description: "Download cluster credentials and merge them into\nyour local kubeconfig (~/.kube/config).\n\nAfter this you can use kubectl against the cluster.",
				AIHint:      "Getting kubeconfig credentials. Mention admin vs user credentials and RBAC.",
				Params: []Param{
					{Name: "resource-group", Description: "Resource group name", Required: true},
					{Name: "name", Description: "Cluster name", Required: true},
					{Name: "admin", Description: "Get admin credentials", Required: false, Options: []string{"yes", "no"}, Default: "no"},
				},
				Build: func(p map[string]string) *exec.Cmd {
					args := []string{"aks", "get-credentials",
						"--resource-group", p["resource-group"],
						"--name", p["name"],
					}
					if p["admin"] == "yes" {
						args = append(args, "--admin")
					}
					return exec.Command("az", args...)
				},
			},
			{
				Name:        "Scale Cluster",
				Description: "Scale the default node pool to the specified node count.",
				AIHint:      "Scaling cluster nodes. Suggest autoscaler as an alternative.",
				Params: []Param{
					{Name: "resource-group", Description: "Resource group name", Required: true},
					{Name: "name", Description: "Cluster name", Required: true},
					{Name: "node-count", Description: "Desired node count", Required: true},
				},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("az", "aks", "scale",
						"--resource-group", p["resource-group"],
						"--name", p["name"],
						"--node-count", p["node-count"],
					)
				},
			},
			{
				Name:        "Upgrade Cluster",
				Description: "Upgrade the cluster control plane and nodes\nto the specified Kubernetes version.",
				AIHint:      "Upgrading AKS cluster. Mention checking available versions first and upgrade strategy.",
				Params: []Param{
					{Name: "resource-group", Description: "Resource group name", Required: true},
					{Name: "name", Description: "Cluster name", Required: true},
					{Name: "kubernetes-version", Description: "Target K8s version", Required: true},
				},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("az", "aks", "upgrade",
						"--resource-group", p["resource-group"],
						"--name", p["name"],
						"--kubernetes-version", p["kubernetes-version"],
					)
				},
			},
			{
				Name:        "Delete Cluster",
				Description: "Delete an AKS cluster and all associated resources.\n\n⚠ This is destructive and cannot be undone.",
				AIHint:      "Deleting AKS cluster. Warn about data loss and suggest backup steps.",
				Params: []Param{
					{Name: "resource-group", Description: "Resource group name", Required: true},
					{Name: "name", Description: "Cluster name", Required: true},
				},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("az", "aks", "delete",
						"--resource-group", p["resource-group"],
						"--name", p["name"],
						"--yes", "--no-wait",
					)
				},
			},
			{
				Name:        "Show Cluster",
				Description: "Show details of a specific AKS cluster,\nincluding provisioning state, FQDN, and node pool config.",
				AIHint:      "Showing AKS cluster details. Highlight important fields like provisioning state and network profile.",
				Params: []Param{
					{Name: "resource-group", Description: "Resource group name", Required: true},
					{Name: "name", Description: "Cluster name", Required: true},
				},
				Build: func(p map[string]string) *exec.Cmd {
					return exec.Command("az", "aks", "show",
						"--resource-group", p["resource-group"],
						"--name", p["name"],
						"-o", "table",
					)
				},
			},
		},
	}
}

func withDefault(val, def string) string {
	if val == "" {
		return def
	}
	return val
}
