package main

import (
	"fmt"
	"os"
	"syscall"
)

const (
	mntLayerPath    = "/root/mnt"
	workLayerPath   = "/root/work"
	writeLayerPath  = "/root/write"
	readLayerPath   = "busybox"
	mntOldLayerPath = ".mnt_old"
)

// 给 overlay 使用的临时目录
func workerLayer(name string) string {
	return fmt.Sprintf("%s/%s", workLayerPath, name)
}

// 操作目标目录 合并了 读写层 数据的目录 新 root 目录
func mntLayer(name string) string {
	return fmt.Sprintf("%s/%s", mntLayerPath, name)
}

// 写影响文件存储位置
func writeLayer(name string) string {
	return fmt.Sprintf("%s/%s", writeLayerPath, name)
}

// 老 root 目录
func mntOldLayer(name string) string {
	return fmt.Sprintf("%s/%s", mntLayer(name), mntOldLayerPath)
}

func InitOverlay(name string) {
	Mkdir(mntLayer(name))
	Mkdir(workerLayer(name))
	Mkdir(writeLayer(name))
	// 挂载 overlay 系统
	data := fmt.Sprintf("upperdir=%s,lowerdir=%s,workdir=%s",
		writeLayer(name), readLayerPath, workerLayer(name))
	err := syscall.Mount("overlay", mntLayer(name), "overlay", 0, data)
	HandleErr(err)
	// 切换根目录 先指定根目录为私有的 再挂载新的 根目录 保证挂载新的根目录处于新的文件系统 PivotRoot 需要新老目录不再同一个文件系统
	err = syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, "")
	HandleErr(err)
	err = syscall.Mount(mntLayer(name), mntLayer(name), "bind", syscall.MS_BIND|syscall.MS_REC, "")
	HandleErr(err)
	Mkdir(mntOldLayer(name)) // 切换根目录
	err = syscall.PivotRoot(mntLayer(name), mntOldLayer(name))
	HandleErr(err)
}

func CleanOverlay(name string) {
	// 先取消挂载 联合文件系统
	err := syscall.Unmount(mntLayer(name), 0)
	HandleErr(err)
	// 移除相关目录
	err = os.RemoveAll(mntLayer(name))
	HandleErr(err)
	err = os.RemoveAll(workerLayer(name))
	HandleErr(err)
	err = os.RemoveAll(writeLayer(name))
	HandleErr(err)
	err = os.RemoveAll(mntOldLayer(name))
	HandleErr(err)
}
