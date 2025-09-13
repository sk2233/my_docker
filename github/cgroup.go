package main

import (
	"os"
	"path"
	"strconv"
)

const (
	cgroupPath = "/sys/fs/cgroup"
)

func InitCgroups(pid int, name string) {
	// 设置 cpu 限制
	cpuPath := path.Join(cgroupPath, "cpu", name)
	Mkdir(cpuPath)
	// 设置时间片大小 默认 100_000 即 100ms
	err := os.WriteFile(path.Join(cpuPath, "cpu.cfs_quota_us"), []byte("50000"), 0700)
	HandleErr(err) // 设置对该 pid 生效
	err = os.WriteFile(path.Join(cpuPath, "tasks"), []byte(strconv.Itoa(pid)), 0644)
	HandleErr(err)
	// 设置内存限制
	memoryPath := path.Join(cgroupPath, "memory", name)
	Mkdir(memoryPath)
	// 设置内存
	err = os.WriteFile(path.Join(memoryPath, "memory.limit_in_bytes"), []byte("100m"), 0700)
	HandleErr(err)
	err = os.WriteFile(path.Join(memoryPath, "tasks"), []byte(strconv.Itoa(pid)), 0644)
	HandleErr(err)
}

func CleanCgroups(name string) {
	// 删除 cpu 内存 配置
	cpuPath := path.Join(cgroupPath, "cpu", name)
	err := os.RemoveAll(cpuPath)
	HandleErr(err)
	memoryPath := path.Join(cgroupPath, "memory", name)
	err = os.RemoveAll(memoryPath)
	HandleErr(err)
}
