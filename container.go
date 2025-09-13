package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"syscall"

	"github.com/sirupsen/logrus"
)

func NewParentProcess(tty bool, commands []string, id string, envs []string) *exec.Cmd {
	args := []string{"init"} // 这里的 init 指令就用用来在子进程中调用 initCommand
	args = append(args, commands...)
	cmd := exec.Command("/proc/self/exe", args...) // 自己调用自己
	cmd.SysProcAttr = &syscall.SysProcAttr{        // 命名空间隔离
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS |
			syscall.CLONE_NEWNET | syscall.CLONE_NEWIPC,
	}
	cmd.Env = append(os.Environ(), envs...)
	// 写入常用命令环境变量
	cmd.Env = append(cmd.Env, "PATH=/bin:/sbin:/usr/sbin:/usr/bin:/usr/local/sbin:/usr/local/bin")
	logrus.Info(args)
	if tty {
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	} else {
		// 对于后台运行容器，将 stdout、stderr 重定向到日志文件中，便于后续查看
		dirPath := path.Join(infoLoc, id)
		Mkdir(dirPath)
		stdLogFilePath := path.Join(dirPath, logFile)
		stdLogFile, err := os.Create(stdLogFilePath)
		HandleErr(err)
		cmd.Stdout = stdLogFile
		cmd.Stderr = stdLogFile
	}
	cmd.Dir = path.Join(rootPath, "merged")
	return cmd
}

func RunContainerInitProcess(command string, args []string) error {
	logrus.Infof("command:%s", command)
	// 设置为私有避免 mount proc 外泄 影响宿主机的配置
	_ = syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, "")
	pwd, err := os.Getwd()
	if err != nil {
		logrus.Errorf("Get current location error %v", err)
		return err
	}
	logrus.Infof("Current location is %s", pwd)
	if err = pivotRoot(pwd); err != nil {
		logrus.Errorf("pivotRoot failed,detail: %v", err)
		return err
	}
	flags := syscall.MS_NOEXEC | syscall.MS_NOSUID | syscall.MS_NODEV
	_ = syscall.Mount("proc", "/proc", "proc", uintptr(flags), "")
	// 由于前面 pivotRoot 切换了 rootfs，因此这里重新 mount 一下 /dev 目录
	_ = syscall.Mount("tmpfs", "/dev", "tmpfs", syscall.MS_NOSUID|syscall.MS_STRICTATIME, "mode=755")
	binPath, err := exec.LookPath(command)           // 寻找 bin 路径下的全路径 sh -> /bin/sh
	HandleErr(err)                                   // syscall.Exec 必须使用全路径
	return syscall.Exec(binPath, args, os.Environ()) // 也可以使用管道传递参数
}

func pivotRoot(root string) error {
	/**
	  NOTE：PivotRoot调用有限制，newRoot和oldRoot不能在同一个文件系统下。
	  因此，为了使当前root的老root和新root不在同一个文件系统下，这里把root重新mount了一次。
	  bind mount是把相同的内容换了一个挂载点的挂载方法
	*/
	if err := syscall.Mount(root, root, "bind", syscall.MS_BIND|syscall.MS_REC, ""); err != nil {
		return err
	}
	// 创建 rootfs/.pivot_root 目录用于存储 old_root
	pivotDir := filepath.Join(root, ".pivot_root")
	if err := os.Mkdir(pivotDir, 0777); err != nil {
		return err
	}
	// 执行pivot_root调用,将系统rootfs切换到新的rootfs,
	// PivotRoot调用会把 old_root挂载到pivotDir,也就是rootfs/.pivot_root,挂载点现在依然可以在mount命令中看到
	if err := syscall.PivotRoot(root, pivotDir); err != nil {
		return err
	}
	// 修改当前的工作目录到根目录
	if err := syscall.Chdir("/"); err != nil {
		return err
	}

	// 最后再把old_root umount了，即 umount rootfs/.pivot_root
	// 由于当前已经是在 rootfs 下了，就不能再用上面的rootfs/.pivot_root这个路径了,现在直接用/.pivot_root这个路径即可
	pivotDir = filepath.Join("/", ".pivot_root")
	if err := syscall.Unmount(pivotDir, syscall.MNT_DETACH); err != nil {
		return err
	}
	// 删除临时文件夹
	return os.Remove(pivotDir)
}

func stopContainer(containerId string) {
	// 1. 根据容器Id查询容器信息
	containerInfo, err := getInfoByContainerId(containerId)
	HandleErr(err)
	// 2.发送SIGTERM信号
	if err = syscall.Kill(containerInfo.Pid, syscall.SIGTERM); err != nil {
		logrus.Errorf("kill container error %v", err)
	}
	// 3.修改容器信息，将容器置为STOP状态，并清空PID
	containerInfo.Status = STOP
	containerInfo.Pid = -1
	newContentBytes, err := json.Marshal(containerInfo)
	// 4.重新写回存储容器信息的文件
	configFilePath := path.Join(infoLoc, containerId, confFile)
	err = os.WriteFile(configFilePath, newContentBytes, 0622)
	HandleErr(err)
	DeleteWorkSpace(containerInfo.Volume)
}

func removeContainer(id string, force bool) {
	containerInfo, err := getInfoByContainerId(id)
	HandleErr(err)

	switch containerInfo.Status {
	case STOP: // STOP 状态容器直接删除即可
		dirPath := path.Join(infoLoc, id)
		err = os.RemoveAll(dirPath)
		HandleErr(err)
	case RUNNING: // RUNNING 状态容器如果指定了 force 则先 stop 然后再删除
		if !force {
			logrus.Errorf("Couldn't remove running container [%s], Stop the container before attempting removal or"+
				" force remove", id)
			return
		}
		stopContainer(id)
		removeContainer(id, force)
	default:
		logrus.Errorf("Couldn't remove container,invalid status %s", containerInfo.Status)
		return
	}
}
