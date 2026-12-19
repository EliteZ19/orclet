package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/EliteZ19/orca/pkg/types"
	"github.com/EliteZ19/orclet/internals/config"
	"github.com/moby/moby/client"
)

func RegisterNode(ctx context.Context, cfg *config.Config) (*string, error) {
	type payload struct {
		Name           string  `json:"name"`
		CapacityCpu    int64   `json:"capacity_cpu_millis"`
		CapacityMemory int64   `json:"capacity_memory_bytes"`
		Address        *string `json:"address,omitempty"`
	}

	dockerClient, err := client.New(client.FromEnv)
	if err != nil {
		return nil, err
	}

	defer dockerClient.Close()

	sysInfo, err := dockerClient.Info(ctx, client.InfoOptions{})
	if err != nil {
		return nil, err
	}

	if sysInfo.Info.OSType != "linux" {
		return nil, fmt.Errorf("Docker not set to 'Linux' container change docker settings to register node")
	}

	data := payload{
		Name: cfg.Name,
	}

	if cfg.Address != nil {
		data.Address = cfg.Address
	}

	if cfg.CapacityCPU != nil {
		data.CapacityCpu = *cfg.CapacityCPU
	} else {
		data.CapacityCpu = int64(sysInfo.Info.NCPU * 1000)
	}

	if cfg.CapacityMemory != nil {
		data.CapacityMemory = *cfg.CapacityMemory
	} else {
		data.CapacityMemory = sysInfo.Info.MemTotal
	}

	body, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("http://%s/api/v1/nodes/register", cfg.Server)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cfg.Token))

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()

	if res.StatusCode == 401 {
		return nil, fmt.Errorf("Error: Unauthorized — check --token or the token saved in config file")
	} else if res.StatusCode == 409 {
		return nil, fmt.Errorf("Error: Node Name Already registered with another address, either delete the previous entry or register with a new name")
	} else if res.StatusCode > 399 {
		return nil, fmt.Errorf("Error: status code %d", res.StatusCode)
	}

	var node types.Node

	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&node); err != nil {
		return nil, err
	}

	// fmt.Printf("%v", err)

	return &node.Address, nil
}

func SendHeartBeat(ctx context.Context, cfg *config.Config) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	heartBeat := types.HeartBeat{
		Address:  *cfg.Address,
	}

	dockerClient, err := client.New(client.FromEnv)
	if err != nil {
		log.Printf("Stopping HeartBeat Because: %v", err)
		return
	}

	defer dockerClient.Close()

outer:
	for {
		heartBeat.Replicas = make([]types.Replica, 0)

		if _, err := dockerClient.Ping(ctx, client.PingOptions{}); err != nil {
			log.Printf("%v", err)
			heartBeat.DockerOk = false
		} else {
			heartBeat.DockerOk = true
		}

		containers, err := dockerClient.ContainerList(ctx, client.ContainerListOptions{})
		if err != nil {
			log.Printf("%v", err)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue
			}
		}

		for _, container := range containers.Items {

			replica := types.Replica{
				ContainerID:  &container.ID,
				RestartCount: 0,
			}

			result, err := dockerClient.ContainerInspect(ctx, *replica.ContainerID, client.ContainerInspectOptions{})
			if err != nil {
				log.Printf("%v", err)
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					continue outer
				}
			}
			if result.Container.State.Status == "running" {
				replica.Status = types.Running
				cTime := time.Now()
				replica.StartedAt = &cTime
				replica.Ready = true
				replica.Health = types.Healthy
			} else if result.Container.State.ExitCode == 0 {
				replica.Status = types.Completed
				replica.ExitCode = &result.Container.State.ExitCode
				replica.Ready = false
				replica.Health = types.Unhealthy
			} else if result.Container.State.ExitCode == 1 {
				replica.Status = types.Failed
				replica.ExitCode = &result.Container.State.ExitCode
				replica.Ready = false
				replica.Health = types.Unhealthy
			}

			heartBeat.Replicas = append(heartBeat.Replicas, replica)

		}

		body, err := json.Marshal(heartBeat)
		if err != nil {
			log.Printf("%v", err)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue outer
			}
		}

		url := fmt.Sprintf("http://%s/api/v1/nodes/%s/heartbeat", cfg.Server, cfg.Name)
		req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
		if err != nil {
			log.Printf("%v", err)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue outer
			}
		}

		req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", cfg.Token))

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Printf("%v", err)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue outer
			}
		}

		if res.StatusCode == 401 {
			log.Printf("Error: Unauthorized — check --token or the token saved in config file, restart the node")
			return
		} else if res.StatusCode == 409 {
			log.Printf("Error: Node Name Already registered with another address, either delete the previous entry or register with a new name")
			return
		} else if res.StatusCode == 404 {
			log.Printf("Error: Node is no longer registered, re-register the node")
			return
		}else if res.StatusCode > 399 {
			log.Printf("Error: status code %d", res.StatusCode)
			return
		}

		res.Body.Close()

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			continue
		}
	}
}
