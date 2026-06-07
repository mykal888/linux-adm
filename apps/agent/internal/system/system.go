package system

import (
	"context"
	"log"
	"time"

	"fleet-agent/internal/client"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
)

func StartHeartbeat(ctx context.Context, ws *client.WSClient) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Need a reference to AgentID to send with heartbeat, though the WS connection is already authenticated.
	// For simplicity, we assume WSClient can provide the AgentID or we can rely on the server matching it.
	// We'll read from config to get the Agent ID.
	config, _ := client.LoadConfig()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sendHeartbeat(ws, config.AgentID)
		}
	}
}

func sendHeartbeat(ws *client.WSClient, agentID string) {
	cpuPercent, _ := cpu.Percent(0, false)
	var cpuUsage int
	if len(cpuPercent) > 0 {
		cpuUsage = int(cpuPercent[0])
	}

	vm, _ := mem.VirtualMemory()
	du, _ := disk.Usage("/")
	info, _ := host.Info()

	payload := map[string]interface{}{
		"type": "heartbeat",
		"payload": map[string]interface{}{
			"agent_id":  agentID,
			"cpu":       cpuUsage,
			"ram_used":  int(vm.Used / 1024 / 1024), // MB
			"disk_used": int(du.UsedPercent),
			"uptime":    int(info.Uptime),
		},
	}

	if err := ws.Send(payload); err != nil {
		log.Printf("Failed to send heartbeat: %v", err)
	}
}
