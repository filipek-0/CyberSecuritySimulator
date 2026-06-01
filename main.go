package main

import (
	"fmt"
	"time"
	//"math/rand"
)

func (n *Network) Update(malware Malware) {
	// store newly infected nodes in a map, so that newly infected nodes do not transfer virus the same update
	newInfections := make(map[int]bool)
	newInfectedEdges := make(map[string]bool)

	for _, node := range n.Nodes {
		node.IdleMetrics()
		if node.Status == StatusInfected {
			// check all connected nodes
			neighbours := n.Edges[node.ID]
			for _, neighbourID := range neighbours {
				neighbour := n.Nodes[neighbourID]
				// to be infected: 1. node must be healthy, 2. OS and port must match malware target, 3. impact > patch level
				if neighbour.Status == StatusHealthy && neighbour.OS == malware.TargetOS &&
					portMatches(neighbour, malware.TargetPorts) && malware.ImpactLevel >= neighbour.PatchLevel {
					newInfections[neighbourID] = true
					key := fmt.Sprintf("%d-%d", min(node.ID, neighbourID), max(node.ID, neighbourID))
					newInfectedEdges[key] = true;
				}
			}
		}
	}

	for key := range newInfectedEdges {
    	n.InfectedEdges[key] = true
	}

	for id := range newInfections {
		curr := n.Nodes[id]
		curr.Status = StatusInfected

		switch malware.Type {
		case TypeRansomware:
			curr.ImpactState = StateEncrypted
			curr.Metrics["cpu_usage"] = curr.Metrics["cpu_max"]
			curr.Metrics["ram_usage"] = curr.Metrics["ram_max"]
		case TypeDDoS:
			curr.ImpactState = StateBotnetMember
		case TypeWorm:
			curr.ImpactState = StateNone
		}
	}
}

func main() {
	// number of routers, number of total nodes
	network := generateSubnetNetwork(7, 60)

	go StartServer(network)

	network.PrintNetwork()

	network.Nodes[1].Status = "Infected"

	malware := Malware{
		Name:        "EvilHacker",
		Type:        "Ransomware",
		TargetOS:    "Linux",
		TargetPorts: []int{445, 22},
		ImpactLevel: 6,
		SpreadRate:  0.7,
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	fmt.Printf("\n=== INITIAL STAGE ===\n")
	network.PrintNetwork()

	tickCounter := 1
	for range ticker.C {
		fmt.Printf("\n=== SIMULATION TICK %d ===\n", tickCounter)

		// Execute the system mutations
		network.Update(malware)

		// Render your beautiful table dashboard
		network.PrintNetwork()

		tickCounter++
		if tickCounter > 20 {
			fmt.Println("Testing sequence complete.")
			break
		}
	}
}
