//go:build unix

package system

import (
	"context"
	"runtime"

	"github.com/acobaugh/osrelease"
	"github.com/moby/moby/api/types/image"
	"github.com/moby/moby/api/types/system"
	"github.com/moby/moby/client"
	"github.com/shirou/gopsutil/v3/disk"
	"golang.org/x/sys/unix"
)

func GetSystemInformation() (*Information, error) {
	k, err := KernelVersion()
	if err != nil {
		return nil, err
	}

	version, info, err := GetDockerInfo(context.Background())
	if err != nil {
		return nil, err
	}

	var os string
	if runtime.GOOS == "darwin" {
		os = "macOS"
	} else {
		release, err := osrelease.Read()
		if err != nil {
			return nil, err
		}
		if release["PRETTY_NAME"] != "" {
			os = release["PRETTY_NAME"]
		} else if release["NAME"] != "" {
			os = release["NAME"]
		} else {
			os = info.OperatingSystem
		}
	}

	var filesystem string
	for _, v := range info.DriverStatus {
		if v[0] != "Backing Filesystem" {
			continue
		}
		filesystem = v[1]
		break
	}

	return &Information{
		Version: Version,
		Docker: DockerInformation{
			Version: version.Version,
			Cgroups: DockerCgroups{
				Driver:  info.CgroupDriver,
				Version: info.CgroupVersion,
			},
			Containers: DockerContainers{
				Total:   info.Containers,
				Running: info.ContainersRunning,
				Paused:  info.ContainersPaused,
				Stopped: info.ContainersStopped,
			},
			Storage: DockerStorage{
				Driver:     info.Driver,
				Filesystem: filesystem,
			},
			Runc: DockerRunc{
				Version: info.RuncCommit.ID,
			},
		},
		System: System{
			Architecture:  runtime.GOARCH,
			CPUThreads:    runtime.NumCPU(),
			MemoryBytes:   info.MemTotal,
			KernelVersion: k,
			OS:            os,
			OSType:        runtime.GOOS,
		},
	}, nil
}

func getDiskForPath(path string, partitions []disk.PartitionStat) (string, string, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return "", "", err
	}

	for _, part := range partitions {
		var pStat unix.Statfs_t
		if err := unix.Statfs(part.Mountpoint, &pStat); err != nil {
			continue
		}
		if stat.Fsid == pStat.Fsid {
			return part.Device, part.Mountpoint, nil
		}
	}

	return "", "", nil // No error, but couldn't find the disk
}

// Gets the system release name.
func getSystemName() (string, error) {
	if runtime.GOOS == "darwin" {
		return "darwin", nil
	}
	// use osrelease to get release version and ID
	release, err := osrelease.Read()
	if err != nil {
		return "", err
	}
	return release["ID"], nil
}

func GetDockerDiskUsage(ctx context.Context) (*DockerDiskUsage, error) {
	// TODO: find a way to re-use the client from the docker environment.
	c, err := client.New(client.FromEnv)
	if err != nil {
		return &DockerDiskUsage{}, err
	}
	defer c.Close()

	d, err := c.DiskUsage(ctx, client.DiskUsageOptions{
		Containers: true,
		Images:     true,
		BuildCache: true,
	})
	if err != nil {
		return &DockerDiskUsage{}, err
	}

	return &DockerDiskUsage{
		ImagesTotal:    int(d.Images.TotalCount),
		ImagesActive:   d.Images.ActiveCount,
		ImagesSize:     d.Images.TotalSize,
		ContainersSize: d.Containers.TotalSize,
		BuildCacheSize: d.BuildCache.TotalSize,
	}, nil
}

func PruneDockerImages(ctx context.Context) (image.PruneReport, error) {
	// TODO: find a way to re-use the client from the docker environment.
	c, err := client.New(client.FromEnv)
	if err != nil {
		return image.PruneReport{}, err
	}
	defer c.Close()

	prune, err := c.ImagePrune(ctx, client.ImagePruneOptions{})
	if err != nil {
		return image.PruneReport{}, err
	}
	return prune.Report, nil
}

func GetDockerInfo(ctx context.Context) (client.ServerVersionResult, system.Info, error) {
	// TODO: find a way to re-use the client from the docker environment.
	c, err := client.New(client.FromEnv)
	if err != nil {
		return client.ServerVersionResult{}, system.Info{}, err
	}
	defer c.Close()

	dockerVersion, err := c.ServerVersion(ctx, client.ServerVersionOptions{})
	if err != nil {
		return client.ServerVersionResult{}, system.Info{}, err
	}

	dockerInfo, err := c.Info(ctx, client.InfoOptions{})
	if err != nil {
		return client.ServerVersionResult{}, system.Info{}, err
	}

	return dockerVersion, dockerInfo.Info, nil
}
