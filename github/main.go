package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// https://github.com/HobbyBear/tinydocker

func main() {
	if len(os.Args) < 4 {
		panic("args not enough")
	}
	switch os.Args[1] {
	// ./my_docker run name cmd
	case "run":
		initCmd, err := os.Readlink("/proc/self/exe")
		HandleErr(err)
		os.Args[1] = "init" // 自己调用自己生成空间全拷贝的子进程
		cmd := exec.Command(initCmd, os.Args[1:]...)
		cmd.SysProcAttr = &syscall.SysProcAttr{
			Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS |
				syscall.CLONE_NEWNET | syscall.CLONE_NEWIPC,
		}
		cmd.Env = os.Environ()
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err = cmd.Start()
		HandleErr(err)
		name := os.Args[2]
		InitCgroups(cmd.Process.Pid, name) // 初始化资源控制
		err = cmd.Wait()
		HandleErr(err)
		CleanCgroups(name) // 删除资源控制
		CleanOverlay(name) // 消除文件系统内容
		// ./my_docker init name cmd
	case "init":
		// 初始化文件系统
		InitOverlay(os.Args[2])
		err := syscall.Chdir("/") // 切换到当前根目录
		HandleErr(err)
		// 不少指令例如 top 依赖 /proc/self/xxx 下的信息需要挂载 proc 保证其可用
		flags := syscall.MS_NOEXEC | syscall.MS_NOSUID | syscall.MS_NODEV
		err = syscall.Mount("proc", "/proc", "proc", uintptr(flags), "")
		HandleErr(err)
		err = syscall.Exec(os.Args[3], os.Args[3:], os.Environ())
		HandleErr(err)
	default:
		panic(fmt.Errorf("unknown command %s", os.Args[1]))
	}
}
