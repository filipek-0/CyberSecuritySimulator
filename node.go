package main

import (
	rand "math/rand"
)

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

func (n *Node) IdleMetrics() {
	// The CPU and RAM load fluctuates on Healthy machines over time
	if n.Status == "Healthy" && n.ImpactState == StateNone {
		minIdleCPU := int(float64(n.Metrics["cpu_max"]) * 0.05)
		maxIdleCPU := int(float64(n.Metrics["cpu_max"]) * 0.25)

		minIdleRAM := int(float64(n.Metrics["ram_max"]) * 0.20)
		maxIdleRAM := int(float64(n.Metrics["ram_max"]) * 0.40)

		n.Metrics["cpu_usage"] = rand.Intn(maxIdleCPU-minIdleCPU) + minIdleCPU
		n.Metrics["ram_usage"] = rand.Intn(maxIdleRAM-minIdleRAM) + minIdleRAM
	}
}
