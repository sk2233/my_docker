package main

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"strconv"
	"syscall"
	"testing"
)

// https://github.com/lixd/mydocker
// https://github.com/HobbyBear/tinydocker

const (
	// 控制内存的子系统 通过 cat /proc/self/mountinfo 获取
	CgroupMemMount = "/sys/fs/cgroup/memory"
)

const (
	MemLimitFile = "memory.limit_in_bytes"
	TaskFile     = "tasks"
)

// 根据类型与名称创建资源组
func NewCgroup(subSys string, name string) string {
	res := path.Join(subSys, name) // 实际就是创建对应文件夹
	if _, err := os.Stat(res); err != nil && os.IsNotExist(err) {
		err = os.Mkdir(res, 0755)
		HandleErr(err)
	}
	return res
}

// 移除资源组实际就是移除对应文件夹
func RemoveCgroup(subSys string, name string) {
	res := path.Join(subSys, name)
	if _, err := os.Stat(res); err != nil && os.IsNotExist(err) {
		return
	}
	err := os.RemoveAll(res)
	HandleErr(err)
}

// 设置内存限制，实际就是在指定资源组的内存管理文件中写入配置
func SetMemLimit(name string, memLimit string) {
	temp := NewCgroup(CgroupMemMount, name)
	err := os.WriteFile(path.Join(temp, MemLimitFile), []byte(memLimit), 0644)
	HandleErr(err)
}

// 进程加入资源组 就是把进程写入资源组进程文件中
func JoinCgroup(subSys string, name string, pid int) {
	temp := NewCgroup(subSys, name)
	err := os.WriteFile(path.Join(temp, TaskFile), []byte(strconv.Itoa(pid)), 0644)
	HandleErr(err)
}

// 切换 root 目录，新老 root 不能在同一个文件系统下
func PivotRoot(root string) {
	// 挂载新文件系统 需要保证 root 与原 root 非同一个文件系统
	err := syscall.Mount(root, root, "bind", syscall.MS_BIND|syscall.MS_REC, "") // 处理老目录
	HandleErr(err)
	pivotRoot := path.Join(root, ".pivot_root") // 处理新目录
	err = os.Mkdir(pivotRoot, 0777)
	HandleErr(err)
	// 把原来的 root 切换到 .pivot_root 挂载新位置到 root
	err = syscall.PivotRoot(root, pivotRoot)
	HandleErr(err)
	err = syscall.Chdir("/") // 切换到根目录
	HandleErr(err)           // 取消老 root 的挂载
	err = syscall.Unmount(pivotRoot, syscall.MNT_DETACH)
	HandleErr(err)
	err = os.RemoveAll(pivotRoot) // 删除临时老目录 取消挂载后改目录就没用了
	HandleErr(err)
}

func main() {
	if len(os.Args) < 3 {
		panic("args not enough")
	}
	switch os.Args[1] {
	case "run": // 在指定环境中运行某个指令
		// 启动子进程 (也就是自己)  创建全新的进程环境
		cmd := exec.Command("/root/my_docker/my_docker", "init", os.Args[2])
		cmd.SysProcAttr = &syscall.SysProcAttr{
			Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS |
				syscall.CLONE_NEWNET | syscall.CLONE_NEWIPC,
		}
		// 如果不需要 tty 可以不转发 输入输出流 非 tty 模式下日志需要重定向到指定文件
		// tty 模式下不需要 退出后直接清除相关信息
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Dir = "/root/docker" // 设置工作目录
		read, writer, err := os.Pipe()
		HandleErr(err) // 创建管道传递给子进程
		cmd.ExtraFiles = append(cmd.ExtraFiles, read, writer)
		cmd.Env = append(os.Environ()) // 环境变量
		err = cmd.Start()
		HandleErr(err)
		fmt.Printf("cmd pid %d\n", cmd.Process.Pid)
		NewCgroup(CgroupMemMount, "my_docker")                   // 初始化资源组
		defer RemoveCgroup(CgroupMemMount, "my_docker")          // 释放资源组
		SetMemLimit("my_docker", "100m")                         // 配置内存
		JoinCgroup(CgroupMemMount, "my_docker", cmd.Process.Pid) // 加入资源组
		cmd.Wait()                                               // 不是 tty 可以不等待子进程结束
	case "init":
		//read := os.NewFile(uintptr(3), "pipe") // 获取管道文件
		//pwd, err := os.Getwd()
		//HandleErr(err)
		//PivotRoot(pwd) // 把当前目录当做根目录
		// 初始化全新的进程环境
		fmt.Printf("curr pid %d\n", os.Getpid())
		// 挂载  proc 文件系统
		err := syscall.Mount("proc", "/proc", "proc",
			uintptr(syscall.MS_NOEXEC|syscall.MS_NOSUID|syscall.MS_NODEV), "")
		HandleErr(err)
		binPath, err := exec.LookPath(os.Args[2]) // 寻找 bin 路径下的全路径 sh -> /bin/sh
		HandleErr(err)
		// 使用指定程序替换当前程序作为进程 1  参数第一个必须就是命令
		err = syscall.Exec(binPath, os.Args[2:3], os.Environ())
		HandleErr(err)
	}
}

func TestNew1(t *testing.T) {
	if os.Args[0] == "./my_docker" { // 容器进程
		fmt.Printf("curr pid %d\n", os.Getpid())
		cmd := exec.Command("sh")
		cmd.SysProcAttr = &syscall.SysProcAttr{}
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		HandleErr(err)
		return
	}

	// 启动子进程 (也就是自己)
	cmd := exec.Command("./my_docker")
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Start()
	HandleErr(err)
	fmt.Printf("cmd pid %d\n", cmd.Process.Pid)
	// 为子进程创建资源组
	err = os.Mkdir(path.Join(CgroupMemMount, "test_mem"), 0755)
	HandleErr(err)
	// 把子进程添加进资源组
	err = os.WriteFile(path.Join(CgroupMemMount, "test_mem", "tasks"),
		[]byte(strconv.Itoa(cmd.Process.Pid)), 0644)
	HandleErr(err)
	// 修改资源组配置
	err = os.WriteFile(path.Join(CgroupMemMount, "test_mem", "memory.limit_in_bytes"), []byte("100m"), 0644)
	HandleErr(err)
	cmd.Wait()
}

// 现在都在用 overlay 文件系统了

func TestSh() {
	cmd := exec.Command("sh")
	cmd.SysProcAttr = &syscall.SysProcAttr{ // 配置克隆那些资源配置
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWIPC | syscall.CLONE_NEWPID |
			syscall.CLONE_NEWNS | syscall.CLONE_NEWNET,
		//| syscall.CLONE_NEWUSER,  用户配置不上
	}
	//cmd.SysProcAttr.Credential = &syscall.Credential{Uid: 0, Gid: 0}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	HandleErr(err)
}
