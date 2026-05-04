-- Example plugin: custom AKS commands
-- This file is loaded by the Lua plugin engine at startup.

print("aks.lua plugin loaded")

-- Future: register custom commands via the plugin API
-- steward.register_command({
--   group = "AKS",
--   name = "Custom Check",
--   description = "A custom health check plugin",
--   run = "az aks show --resource-group myRG --name myCluster -o table"
-- })
