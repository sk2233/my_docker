package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

var (
	baseIP    = []byte{192, 168, 0, 1}
	ipMask    = []byte{255, 255, 0, 0}
	maskCount = 16
)

const (
	ipPath = "/root/my_docker/ip.conf"
)

func BaseIp() string {
	ip := make([]byte, 4)
	for i := 0; i < 4; i++ {
		ip[i] = baseIP[i] & ipMask[i]
	}
	return fmt.Sprintf("%d.%d.%d.%d/%d", ip[0], ip[1], ip[2], ip[3], maskCount)
}

// 192.168.0.1/24  类似这种
func AllocateIP() string {
	bs, err := os.ReadFile(ipPath)
	ipIdx := uint32(0)       // 默认从 0 开始
	if !os.IsNotExist(err) { // 文件存在进行读取
		HandleErr(err)
		temp, err := strconv.ParseUint(string(bs), 10, 32)
		HandleErr(err)
		ipIdx = uint32(temp)
	}
	ipIdx++
	err = os.WriteFile(ipPath, []byte(strconv.Itoa(int(ipIdx))), 0777)
	HandleErr(err)
	ip := make([]byte, 4)
	binary.BigEndian.PutUint32(ip, ipIdx)
	for i := 0; i < 4; i++ {
		ip[i] += baseIP[i] & ipMask[i]
	}
	return fmt.Sprintf("%d.%d.%d.%d/%d", ip[0], ip[1], ip[2], ip[3], maskCount)
}

const (
	bridgeName = "my_docker"
)

// yum install bridge-utils 下面的操作需要确保安装了网桥管理工具

// syscall.Exec 与 exec.Command 相比会使用新进程替换原来的进程，且命令必须是绝对路径，Exec 是一种进程替换操作

// 初始化默认网桥，所有容器逻辑都接在该网桥 也可以设置多个网桥，容器可以选择不同网桥
func InitBridge() {
	// brctl show  判断默认网桥是否已经存在
	bs, err := exec.Command("brctl", "show").Output()
	HandleErr(err)
	if strings.Contains(string(bs), bridgeName) {
		return
	}
	// 添加默认网桥
	err = exec.Command("brctl", "addbr", bridgeName).Run()
	HandleErr(err)
	// 分配地址与路由规则
	err = exec.Command("ip", "addr", "add", AllocateIP(), "dev", bridgeName).Run()
	HandleErr(err)
	// 启用网桥
	err = exec.Command("ip", "link", "set", bridgeName, "up").Run()
	HandleErr(err)
	// 启用转发表使可以访问外部网络
	// -t nat 操作转发表
	// -A POSTROUTING  对出口数据包做转换
	// -s 172.18.0.0/24 匹配特定端口
	// -o bridgeName 从指定端口输出
	// -j MASQUERADE 自动进行地址转换操作
	err = exec.Command("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", BaseIp(),
		"-o", bridgeName, "-j", "MASQUERADE").Run()
	HandleErr(err)
}

// 移除默认网桥
func DeleteBridge() {
	// 移除转发表
	// -t nat 操作转发表
	// -D POSTROUTING  删除转发表
	// -s 172.18.0.0/24 匹配特定端口
	// -o bridgeName 从指定端口输出
	// -j MASQUERADE 自动进行地址转换操作
	err := exec.Command("iptables", "-t", "nat", "-D", "POSTROUTING", "-s", BaseIp(),
		"-o", bridgeName, "-j", "MASQUERADE").Run()
	HandleErr(err)
	// 停止网桥
	err = exec.Command("ip", "link", "set", bridgeName, "down").Run()
	HandleErr(err)
	// 删除网桥
	err = exec.Command("brctl", "delbr", bridgeName).Run()
	HandleErr(err)
}

// 为容器创建网络连接
func InitNetwork(name string, pid int) string {
	// 获取容器网络空间
	netSpace := fmt.Sprintf("/proc/%d/ns/net", pid)
	// 创建双向网络接口
	vethIn, vethOut := fmt.Sprintf("%s_in", name), fmt.Sprintf("%s_out", name)
	err := exec.Command("ip", "link", "add", vethIn, "type", "veth", "peer", "name", vethOut).Run()
	HandleErr(err)
	// 把双向网络的一端放入容器网络空间
	err = exec.Command("ip", "link", "set", vethIn, "netns", strconv.Itoa(pid)).Run()
	HandleErr(err)
	// 把网络接口的另一端放入网桥
	err = exec.Command("brctl", "addif", bridgeName, vethOut).Run()
	HandleErr(err)
	// 对容器网络空间内的一端配置ip并启用
	ip := AllocateIP()
	err = exec.Command("nsenter", "--net="+netSpace, "ip", "addr", "add", ip, "dev", vethIn).Run()
	HandleErr(err)
	err = exec.Command("nsenter", "--net="+netSpace, "ip", "link", "set", vethIn, "up").Run()
	HandleErr(err)
	// 启动连接网桥的一端网络接口
	err = exec.Command("ip", "link", "set", vethOut, "up").Run()
	HandleErr(err)
	return ip
}
