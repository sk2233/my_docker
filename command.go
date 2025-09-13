package main

import (
	"fmt"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli"
)

var runCommand = cli.Command{
	Name: "run",
	Usage: `Create a container with namespace and cgroups limit
			my_docker run -it [command]`,
	Flags: []cli.Flag{
		cli.BoolFlag{
			Name:  "it", // 简单起见，这里把 -i 和 -t 参数合并成一个
			Usage: "enable tty",
		},
		cli.StringFlag{
			Name:  "mem", // 限制进程内存使用量，为了避免和 stress 命令的 -m 参数冲突 这里使用 -mem,到时候可以看下解决冲突的方法
			Usage: "memory limit,e.g.: -mem 100m",
		},
		cli.StringFlag{
			Name:  "cpu",
			Usage: "cpu quota,e.g.: -cpu 100", // 限制进程 cpu 使用率
		},
		cli.StringFlag{
			Name:  "cpuset",
			Usage: "cpuset limit,e.g.: -cpuset 2,4", // 限制进程 cpu 使用率
		},
		cli.StringFlag{ // 数据卷
			Name:  "v",
			Usage: "volume,e.g.: -v /ect/conf:/etc/conf",
		},
		cli.StringFlag{
			Name:  "name",
			Usage: "container name",
		},
		cli.StringSliceFlag{ // 增加 -e flag
			Name:  "e",
			Usage: "set environment,e.g. -e name=mydocker",
		},
		cli.BoolFlag{ // 是否需要网络连接到默认网桥
			Name:  "net",
			Usage: "container network，e.g. -net",
		},
	},
	Action: func(c *cli.Context) error {
		if len(c.Args()) < 1 {
			return fmt.Errorf("missing container command")
		}
		cmds := []string(c.Args())
		tty := c.Bool("it")
		resConf := &ResourceConfig{
			MemoryLimit: c.String("mem"),    // 内存控制
			CpuSet:      c.String("cpuset"), // cpu 数量控制
			CpuCfsQuota: c.Int("cpu"),       // cpu 时间片控制
		}
		logrus.Info("resConf:", resConf)
		volume := c.String("v")
		name := c.String("name")
		envs := c.StringSlice("e") // 获取 env 并传递
		network := c.Bool("net")
		NewWorkSpace(volume)

		id := GenerateContainerID()
		// 如果未指定容器名，则使用随机生成的containerID
		if name == "" {
			name = id
		}
		parent := NewParentProcess(tty, cmds, id, envs)
		err := parent.Start()
		HandleErr(err)
		cgroupManager := NewCgroupManager("mydocker-cgroup")
		defer cgroupManager.Destroy()
		_ = cgroupManager.Set(resConf)
		_ = cgroupManager.Apply(parent.Process.Pid, resConf)
		ip := ""
		if network {
			ip = InitNetwork(name, parent.Process.Pid)
		}
		err = RecordContainerInfo(parent.Process.Pid, cmds, name, id, volume, ip)
		HandleErr(err)
		if tty { // 非 tty 删除容器时再删除
			_ = parent.Wait()
			DeleteWorkSpace(volume)
			DeleteContainerInfo(id)
		}
		return nil
	},
}

var initCommand = cli.Command{
	Name:  "init",
	Usage: "Init container process run user's process in container. Do not call it outside",
	Action: func(c *cli.Context) error {
		logrus.Infof("init come on")
		cmds := c.Args()
		logrus.Infof("command: %s", cmds[0])
		err := RunContainerInitProcess(cmds[0], cmds)
		HandleErr(err)
		return err
	},
}

var listCommand = cli.Command{
	Name:  "ps",
	Usage: "list all the containers",
	Action: func(context *cli.Context) error {
		ListContainers()
		return nil
	},
}

var logCommand = cli.Command{
	Name:  "logs",
	Usage: "print logs of a container",
	Action: func(context *cli.Context) error {
		if len(context.Args()) < 1 {
			return fmt.Errorf("please input your container name")
		}
		containerName := context.Args().Get(0)
		logContainer(containerName)
		return nil
	},
}

var stopCommand = cli.Command{
	Name:  "stop",
	Usage: "stop a container,e.g. mydocker stop 1234567890",
	Action: func(context *cli.Context) error {
		// 期望输入是：mydocker stop 容器Id，如果没有指定参数直接打印错误
		if len(context.Args()) < 1 {
			return fmt.Errorf("missing container id")
		}
		containerID := context.Args().Get(0)
		stopContainer(containerID)
		return nil
	},
}

var removeCommand = cli.Command{
	Name:  "rm",
	Usage: "remove unused containers,e.g. mydocker rm 1234567890",
	Flags: []cli.Flag{
		cli.BoolFlag{
			Name:  "f", // 强制删除
			Usage: "force delete running container,",
		}},
	Action: func(context *cli.Context) error {
		if len(context.Args()) < 1 {
			return fmt.Errorf("missing container id")
		}
		containerId := context.Args().Get(0)
		force := context.Bool("f")
		removeContainer(containerId, force)
		return nil
	},
}

var bridgeCommand = cli.Command{
	Name:  "bridge",
	Usage: "container bridge commands",
	Subcommands: []cli.Command{{ // 可以支持多网桥，这里暂时只支持单网桥
		Name:  "create",
		Usage: "create default container bridge",
		Action: func(context *cli.Context) error {
			InitBridge()
			return nil
		},
	}, {
		Name:  "delete",
		Usage: "delete default container network",
		Action: func(context *cli.Context) error {
			DeleteBridge()
			return nil
		},
	}},
}
