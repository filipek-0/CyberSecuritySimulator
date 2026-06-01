package main

import (
	fmt "fmt"
	math "math"
	rand "math/rand"
	strings "strings"
)

// dynamic node position and size
func (n *Network) calculateLayout(routersCount int, count int) {
	// constants
	const centerX = 0.5
	const centerY = 0.5
	var bigRadius = 0.2
	const radius = 0.1

	if routersCount > 4 {
		bigRadius = 0.3
	}

	// group nodes by ParentID
	clusters := make(map[int][]*Node)
	// group routers
	var routers []*Node

	// logic for adding routers and nodes to correct slices
	for _, node := range n.Nodes {
		if node.ParentID == 0 {
			routers = append(routers, node)
		} else {
			clusters[node.ParentID] = append(clusters[node.ParentID], node)
		}
	}

	// calculate positions
	for i, router := range routers {
		// calculate router positions in a circle
		bigAngle := 2 * math.Pi * float64(i) / float64(len(routers))
		router.X = centerX + bigRadius*math.Cos(bigAngle)
		router.Y = centerY + bigRadius*math.Sin(bigAngle)

		children := clusters[router.ID]
		size := len(children)
		// calculate node positions around router
		for j, child := range children {
			angle := 2 * math.Pi * float64(j) / float64(size)
			child.X = router.X + radius*math.Cos(angle)
			child.Y = router.Y + radius*math.Sin(angle)
		}
	}
}

func generateSubnetNetwork(routersCount int, count int) *Network {
	network := &Network{
		Nodes: make(map[int]*Node),
		Edges: make(map[int][]int),
		InfectedEdges: make(map[string]bool),
	}

	// generate x routers that will have local tree topology with workstations/servers
	for id := 1; id <= routersCount; id++ {
		network.Nodes[id] = &Node{
			ID:         id,
			Name:       fmt.Sprintf("Router-%d", id),
			OS:         "Linux",
			OpenPorts:  []int{22, 80},
			Status:     "Healthy",
			PatchLevel: rand.Intn(10) + 1,
			Metrics: map[string]int{
				"cpu_max":   3200,
				"cpu_usage": 300,
				"ram_max":   16,
				"ram_usage": 6,
			},
			ImpactState: "None",
			X:           0.0,
			Y:           0.0,
			Size:        0.015,
			ParentID:    0,
		}
	}

	// Interconnect all routers to each other (complete graph)
	for i := 1; i <= routersCount; i++ {
		for j := 1; j <= routersCount; j++ {
			if i != j {
				network.Edges[i] = append(network.Edges[i], j)
			}
		}
	}

	for id := routersCount + 1; id <= count; id++ {
		routerID := rand.Intn(routersCount) + 1

		name := fmt.Sprintf("Workstation-%d", id)
		os := OSLinux
		ports := []int{445}
		if id%5 == 0 { // Every 5th machine is a Linux server
			name = fmt.Sprintf("Server-%d", id)
			os = OSLinux
			ports = []int{22, 80}
		}

		network.Nodes[id] = &Node{
			ID:         id,
			Name:       name,
			OS:         os,
			OpenPorts:  ports,
			Status:     "Healthy",
			PatchLevel: rand.Intn(10) + 1, // random number between 1 - 10
			Metrics: map[string]int{
				"cpu_max":   2400,
				"cpu_usage": 300,
				"ram_max":   8,
				"ram_usage": 5,
			},
			ImpactState: "None",
			X:           0.0,
			Y:           0.0,
			Size:        0.0075,
			ParentID:    routerID,
		}

		// helper that calculates location using trigonometry
		network.calculateLayout(routersCount, count)

		network.Edges[id] = append(network.Edges[id], routerID)
		network.Edges[routerID] = append(network.Edges[routerID], id)
	}
	return network
}

func initialiseNetwork() *Network {
	network := &Network{
		Nodes: make(map[int]*Node),
		Edges: make(map[int][]int),
	}
	// initialise nodes in network
	network.Nodes[1] = &Node{
		ID:         1,
		Name:       "Gateway",
		OS:         "Linux",
		OpenPorts:  []int{22, 80},
		Status:     "Healthy",
		PatchLevel: 5,
		Metrics: map[string]int{
			"cpu_max":   3200,
			"cpu_usage": 1200,
			"ram_max":   16,
			"ram_usage": 6,
		},
		ImpactState: "None",
	}

	network.Nodes[2] = &Node{
		ID:         2,
		Name:       "Workstation-1",
		OS:         "Windows",
		OpenPorts:  []int{445},
		Status:     "Healthy",
		PatchLevel: 3,
		Metrics: map[string]int{
			"cpu_max":   2400,
			"cpu_usage": 300,
			"ram_max":   8,
			"ram_usage": 5,
		},
		ImpactState: "None",
	}

	network.Nodes[3] = &Node{
		ID:         3,
		Name:       "Workstation-2",
		OS:         "Windows",
		OpenPorts:  []int{445},
		Status:     "Healthy",
		PatchLevel: 7,
		Metrics: map[string]int{
			"cpu_max":   2400,
			"cpu_usage": 600,
			"ram_max":   8,
			"ram_usage": 3,
		},
		ImpactState: "None",
	}

	network.Nodes[4] = &Node{
		ID:         4,
		Name:       "Database",
		OS:         "Linux",
		OpenPorts:  []int{3306},
		Status:     "Healthy",
		PatchLevel: 3,
		Metrics: map[string]int{
			"cpu_max":   4800,
			"cpu_usage": 1200,
			"ram_max":   32,
			"ram_usage": 16,
		},
		ImpactState: "None",
	}

	network.Edges[1] = []int{2, 3} // Gateway connected to Workstation-1 and Workstation-2
	network.Edges[2] = []int{4}    // Workstation-1 connected to Database
	network.Edges[3] = []int{4}    // Workstation-2 connected to Database

	return network
}

func (n *Network) PrintNetwork() {
	fmt.Print("\033[H\033[2J") // Clear the terminal screen

	fmt.Println(strings.Repeat("=", 78))
	fmt.Printf("%-5s | %-15s | %-10s | %-10s | %-10s | %-5s | %-5s\n", "ID", "Name", "OS", "Status", "Impact", "CPU %", "RAM %")
	fmt.Println(strings.Repeat("-", 78))
	for id, node := range n.Nodes {
		cpuPercent := node.GetCPUPercentage()
		ramPercent := node.GetRAMPercentage()
		fmt.Printf("%-5d | %-15s | %-10s | %-10s | %-10s | %-5d | %-5d\n",
			id, node.Name, node.OS, node.Status, node.ImpactState, cpuPercent, ramPercent)
	}
	return
	fmt.Println(strings.Repeat("=", 78))
	fmt.Println("Connections:")
	fmt.Println(strings.Repeat("-", 78))
	for id, connections := range n.Edges {
		for _, connID := range connections {
			fmt.Printf("%d <-> %d\n", id, connID)
		}
	}
	fmt.Println(strings.Repeat("=", 78))
}
