package main

type StatusState string

const (
	StatusHealthy  StatusState = "Healthy"
	StatusInfected StatusState = "Infected"
	StatusOffline  StatusState = "Offline"
)

type OS string

const (
	OSWindows OS = "Windows"
	OSLinux   OS = "Linux"
	OSMac     OS = "MacOS"
)

type ImpactState string

const (
	StateNone         ImpactState = "None"
	StateEncrypted    ImpactState = "Encrypted"
	StateBotnetMember ImpactState = "Botnet_Member"
	StateOffline      ImpactState = "Offline"
)

type MalwareType string

const (
	TypeRansomware MalwareType = "Ransomware"
	TypeTrojan     MalwareType = "Trojan"
	TypeWorm       MalwareType = "Worm"
	TypeDDoS       MalwareType = "DDoS"
)

type Node struct {
	ID         int         `json:"id"`
	Name       string      `json:"name"`
	OS         OS          `json:"os"` // "Windows", "Linux", "MacOS"
	OpenPorts  []int       `json:"open_ports"`
	Status     StatusState `json:"status"`      // "Healthy", "Infected", "Offline"
	PatchLevel int         `json:"patch_level"` // 1 to 10

	Metrics     map[string]int `json:"metrics"`      // {"cpu_usage": 0.75, "memory_usage": 0.60}
	ImpactState ImpactState    `json:"impact_state"` // "None", "Offline", "DDOS", "Encrypted"
	X           float64        `json:"x"`
	Y           float64        `json:"y"`
	Size        float64        `json:"size"`
	ParentID    int            `json:"parent_id"`
}

type Network struct {
	Nodes map[int]*Node `json:"nodes"` // map with node ID as key
	Edges map[int][]int `json:"edges"` // map with node ID as key and slice of connected node IDs as value
	InfectedEdges map[string]bool `json:"infected_edges"`
}

type Malware struct {
	Name        string      `json:"name"`
	Type        MalwareType `json:"type"`      // "Ransomware", "Trojan", "Worm", "DDoS"
	TargetOS    OS          `json:"target_os"` // "Windows", "Linux", "MacOS"
	TargetPorts []int       `json:"target_ports"`
	ImpactLevel int         `json:"impact_level"` // 1 to 10
	SpreadRate  float64     `json:"spread_rate"`  // 0.0 - 1.0
}
