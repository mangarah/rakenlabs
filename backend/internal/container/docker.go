package container

import (
	"context"
	"io"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

// DockerRuntime drives the Docker Engine API directly (never the CLI).
type DockerRuntime struct {
	cli *client.Client
}

func NewDockerRuntime() (*DockerRuntime, error) {
	cli, err := client.New(client.FromEnv)
	if err != nil {
		return nil, err
	}
	return &DockerRuntime{cli: cli}, nil
}

func (d *DockerRuntime) Pull(ctx context.Context, image string) error {
	res, err := d.cli.ImagePull(ctx, image, client.ImagePullOptions{})
	if err != nil {
		return err
	}
	defer res.Close()
	return res.Wait(ctx)
}

func (d *DockerRuntime) Create(ctx context.Context, spec Spec) error {
	pids := int64(spec.PidsLimit)
	networkMode := spec.Network
	if networkMode == "" {
		networkMode = "bridge"
	}
	_, err := d.cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Name: spec.Name,
		Config: &container.Config{
			Image:  spec.Image,
			Env:    spec.Env,
			Labels: spec.Labels,
			// TTY keeps the log stream raw so the WebSocket endpoint can forward
			// it without demultiplexing Docker's 8-byte frame headers.
			Tty: true,
		},
		HostConfig: &container.HostConfig{
			Resources: container.Resources{
				NanoCPUs:   int64(spec.CPULimit * 1e9),
				Memory:     int64(spec.MemLimitMB) << 20,
				MemorySwap: int64(spec.MemLimitMB) << 20,
				PidsLimit:  &pids,
			},
			NetworkMode: container.NetworkMode(networkMode),
		},
	})
	return err
}

func (d *DockerRuntime) Start(ctx context.Context, name string) error {
	_, err := d.cli.ContainerStart(ctx, name, client.ContainerStartOptions{})
	return err
}

func (d *DockerRuntime) Stop(ctx context.Context, name string) error {
	_, err := d.cli.ContainerStop(ctx, name, client.ContainerStopOptions{})
	return err
}

func (d *DockerRuntime) Restart(ctx context.Context, name string) error {
	_, err := d.cli.ContainerRestart(ctx, name, client.ContainerRestartOptions{})
	return err
}

func (d *DockerRuntime) Remove(ctx context.Context, name string) error {
	_, err := d.cli.ContainerRemove(ctx, name, client.ContainerRemoveOptions{Force: true, RemoveVolumes: true})
	return err
}

func (d *DockerRuntime) Inspect(ctx context.Context, name string) (bool, error) {
	res, err := d.cli.ContainerInspect(ctx, name, client.ContainerInspectOptions{})
	if err != nil {
		return false, err
	}
	return res.Container.State != nil && res.Container.State.Running, nil
}

func (d *DockerRuntime) Logs(ctx context.Context, name string, follow bool) (io.ReadCloser, error) {
	return d.cli.ContainerLogs(ctx, name, client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     follow,
		Tail:       "200",
	})
}
