package main

func (n *Node) GetCPUPercentage() int {
	if n.Metrics["cpu_max"] == 0 {
		return 0
	}
	return (n.Metrics["cpu_usage"] * 100) / n.Metrics["cpu_max"]
}

func (n *Node) GetRAMPercentage() int {
	if n.Metrics["ram_max"] == 0 {
		return 0
	}
	return (n.Metrics["ram_usage"] * 100) / n.Metrics["ram_max"]
}

func portMatches(n *Node, ports []int) bool {
	// check whether any two ports match
	visited := make(map[int]bool)

	for _, port := range n.OpenPorts {
		visited[port] = true
	}

	for _, port := range ports {
		if visited[port] {
			return true
		}
	}
	return false
}