package jobs

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"time"

	"fleet-agent/internal/client"
)

func StartWorkerPool(ctx context.Context, ws *client.WSClient) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-ws.Jobs:
			go handleJob(ctx, ws, job)
		}
	}
}

func handleJob(ctx context.Context, ws *client.WSClient, job map[string]interface{}) {
	jobID, ok := job["job_id"].(string)
	if !ok {
		return
	}
	action, ok := job["action"].(string)
	if !ok {
		return
	}

	if action == "update_packages" {
	    var cmd *exec.Cmd
	    if _, err := exec.LookPath("apt-get"); err == nil {
	        cmd = exec.CommandContext(ctx, "apt-get", "update")
	    } else if _, err := exec.LookPath("dnf"); err == nil {
	        cmd = exec.CommandContext(ctx, "dnf", "check-update")
	    } else {
	        cmd = exec.CommandContext(ctx, "echo", "No package manager found")
	    }

		stdout, err := cmd.StdoutPipe()
		if err != nil {
		    sendError(ws, jobID, err)
			return
		}

		stderr, err := cmd.StderrPipe()
		if err != nil {
		    sendError(ws, jobID, err)
		    return
		}

		if err := cmd.Start(); err != nil {
		    sendError(ws, jobID, err)
			return
		}

		go streamLogs(ws, jobID, "stdout", bufio.NewScanner(stdout))
		go streamLogs(ws, jobID, "stderr", bufio.NewScanner(stderr))

		err = cmd.Wait()
		if err != nil {
		     sendError(ws, jobID, fmt.Errorf("Command finished with error: %v", err))
		} else {
		     sendLogs(ws, jobID, "stdout", "Command completed successfully.")
		}
	}
}

func sendError(ws *client.WSClient, jobID string, err error) {
    sendLogs(ws, jobID, "stderr", err.Error())
}

func sendLogs(ws *client.WSClient, jobID, logType, msg string) {
    ws.Send(map[string]interface{}{
		"type": "log",
		"payload": map[string]interface{}{
			"job_id": jobID,
			"log_type": logType,
			"message": msg,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		},
	})
}

func streamLogs(ws *client.WSClient, jobID, logType string, scanner *bufio.Scanner) {
    for scanner.Scan() {
		line := scanner.Text()
		sendLogs(ws, jobID, logType, line)
	}
}
