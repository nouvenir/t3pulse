# Keep topic assignments across changes to the active list

People can stay subscribed after a project disappears. [Reusing its topic](../../internal/bridge/projects_test.go) for a new project with the same name would send alerts to the old subscribers.

When [switching to per-project routing](../../internal/bridge/routing_test.go), automatic allocation rebuilds the active list on the next scan so every listed project has a topic. Reserved allocation keeps unassigned projects visible so operators can find their IDs and assign topics.
