package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/shirou/gopsutil/v3/host"
)

func Enroll(ctx context.Context, serverURL, token string) error {
	info, _ := host.Info()

	payload := map[string]string{
		"token":    token,
		"hostname": info.Hostname,
		"os":       info.OS,
		"kernel":   info.KernelVersion,
		"ip":       "unknown", // You can refine this with network interfaces
	}

	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, "POST", serverURL+"/api/v1/agent/enroll", bytes.NewBuffer(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("enrollment failed with status %d", resp.StatusCode)
	}

	var res map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return err
	}

	c := &Config{
		ServerURL:  serverURL,
		AgentID:    res["agent_id"],
		AgentToken: res["agent_token"],
	}

	return SaveConfig(c)
}
