```
        .---.
   .-(  o o  )-.
   |  \ ▽ /  |     tui-k8s-steward
   '-(  ☸  )-'     Kubernetes Operations Center
       '---'
```

A lightweight, guided Terminal UI for Kubernetes operations — an opinionated one-stop shop for AKS lifecycle management, Inspektor Gadget observability, and CLI tooling.

```
       .---.                ╭──────────────╮╭──────────────────╮╭────────────────────────╮
  .-(  o o  )-.             │  NAVIGATOR   ││  CONTEXT & HELP  ││  EXECUTION             │
  |  \ ▽ /  |  steward     │              ││                  ││                        │
  '-(  ☸  )-'              │ ▾ ☸ AKS      ││ Create Cluster   ││ $ az aks create \      │
      '---'                │   ▸ Create   ││                  ││   --resource-group rg  │
                           │     Scale    ││ Creates a new    ││   --name myCluster     │
                           │     Upgrade  ││ managed K8s      ││   --node-count 3       │
                           │ ▸ 🔍 Gadget  ││ cluster...       ││   --generate-ssh-keys  │
                           │ ▸ 🧰 Tools   ││                  ││                        │
                           │              ││ 🤖 AI (Ollama)    ││ Merged "myCluster" as  │
                           │              ││ "Consider using  ││ current context in     │
                           │              ││ --zones for HA"  ││ /home/user/.kube/config│
                           │              ││                  ││                        │
                           │  ↑↓=nav      ││                  ││ ✓ exit 0               │
                           ╰──────────────╯╰──────────────────╯╰────────────────────────╯
                            tab=switch panel  q=quit  a=AI suggest  enter=select/run
```

**Three panels:**

1. **Navigator** — Browse command groups (AKS, Inspektor Gadget, Tools), select commands, fill guided parameter forms
2. **Context & Help** — Description of the selected command, plus optional AI-powered suggestions
3. **Execution** — Live output from the running command

## Prerequisites

- [Go 1.24+](https://go.dev/dl/)
- [Azure CLI](https://learn.microsoft.com/cli/azure/install-azure-cli) (`az`) — for AKS commands
- [kubectl](https://kubernetes.io/docs/tasks/tools/) — for Gadget and cluster interaction
- [kubectl-gadget](https://www.inspektor-gadget.io/docs/latest/getting-started/install-cli/) (optional) — for Inspektor Gadget commands

## Build

```bash
# Clone
git clone https://github.com/tatsatmishra/tui-k8s-steward.git
cd tui-k8s-steward

# Download dependencies
go mod tidy

# Build
go build -o steward ./cmd/steward/

# Run
./steward
```

Or run directly without building:

```bash
go run ./cmd/steward/
```

## Keyboard Controls

| Key | Action |
|---|---|
| `↑` / `↓` or `j` / `k` | Navigate commands |
| `enter` | Expand/collapse group, or open param form |
| `tab` / `shift+tab` | Switch between panels |
| `a` | Ask AI for suggestions on selected command |
| `esc` | Exit param form |
| `q` / `ctrl+c` | Quit |

**Inside a parameter form:**

| Key | Action |
|---|---|
| `↑` / `↓` | Move between fields |
| Type | Enter value for the focused field |
| `backspace` | Delete last character |
| `enter` | Run the command |
| `esc` | Cancel and go back |

## AI Setup (Optional)

AI suggestions are optional. Set any one of these to enable the Context panel's AI features:

### OpenAI

```bash
export STEWARD_OPENAI_KEY="sk-..."
```

### Azure OpenAI

```bash
export STEWARD_AZURE_OPENAI_KEY="your-key"
export STEWARD_AZURE_OPENAI_ENDPOINT="https://your-resource.openai.azure.com"
export STEWARD_AZURE_OPENAI_DEPLOYMENT="gpt-4o"
```

### Ollama (Local / Air-Gapped)

```bash
# Start Ollama first: ollama serve
export STEWARD_OLLAMA_URL="http://localhost:11434"
export STEWARD_OLLAMA_MODEL="llama3"   # optional, defaults to llama3
```

## Available Commands

### ☸ AKS (Azure Kubernetes Service)

| Command | Description |
|---|---|
| Create Cluster | Provision a managed AKS cluster |
| List Clusters | List clusters in a resource group or subscription |
| Get Credentials | Download kubeconfig for a cluster |
| Scale Cluster | Scale the default node pool |
| Upgrade Cluster | Upgrade control plane and nodes |
| Show Cluster | Show cluster details |
| Delete Cluster | Delete a cluster (destructive) |

### 🔍 Inspektor Gadget

| Command | Description |
|---|---|
| Deploy Gadget | Install Inspektor Gadget into the cluster |
| Trace TCP | Trace TCP connect/accept/close events |
| Trace DNS | Trace DNS queries and responses |
| Top TCP | Show top TCP connections by bandwidth |
| Snapshot Process | Snapshot all running processes across pods |
| Undeploy Gadget | Remove Inspektor Gadget from the cluster |

### 🧰 Tools

| Command | Description |
|---|---|
| Install kubectl | Install kubectl via `az aks install-cli` |
| Install k9s | Install k9s via Homebrew |
| Install Inspektor Gadget | Install kubectl-gadget via krew |
| Check az CLI | Verify Azure CLI installation |
| Check kubectl | Show kubectl version |

## Plugins (Lua)

Drop `.lua` files into the `plugins/` directory. They are loaded automatically at startup via the embedded [GopherLua](https://github.com/yuin/gopher-lua) engine.

See `plugins/aks.lua` for an example.

## Project Structure

```
tui-k8s-steward/
├── cmd/steward/main.go          # entrypoint
├── internal/
│   ├── tui/
│   │   ├── model.go             # 3-panel Bubble Tea layout
│   │   ├── navigator.go         # Panel 1: tree nav + guided forms
│   │   ├── context.go           # Panel 2: help + AI
│   │   └── executor.go          # Panel 3: command runner
│   ├── registry/
│   │   ├── registry.go          # Command/Group abstraction
│   │   ├── aks.go               # AKS commands
│   │   ├── gadget.go            # Inspektor Gadget commands
│   │   └── tools.go             # Tool install/check commands
│   ├── ai/
│   │   ├── provider.go          # AI backends (OpenAI, Azure, Ollama)
│   │   └── suggest.go           # Contextual suggestion engine
│   └── plugins/
│       └── engine.go            # GopherLua plugin loader
├── plugins/                     # User Lua plugins
│   └── aks.lua
├── go.mod
└── go.sum
```

## License

MIT
