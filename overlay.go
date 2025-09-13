package main

import (
	"fmt"
	"os"
	"path"
	"syscall"

	"github.com/sirupsen/logrus"
)

const (
	rootPath  = "/root/my_docker"
	lowerPath = "/root/my_docker/busybox"
)

// NewWorkSpace Create an Overlay2 filesystem as container root workspace
func NewWorkSpace(volume string) {
	createDirs()
	mountOverlayFS()
	if len(volume) > 0 {
		mntPath := path.Join(rootPath, "merged")
		hostPath, containerPath, err := volumeExtract(volume)
		HandleErr(err)
		mountVolume(mntPath, hostPath, containerPath)
	}
}

// createDirs 创建overlayfs需要的的upper、worker目录
func createDirs() {
	dirs := []string{
		path.Join(rootPath, "merged"),
		path.Join(rootPath, "upper"),
		path.Join(rootPath, "work"),
	}
	for _, dir := range dirs {
		Mkdir(dir)
	}
}

// mountOverlayFS 挂载overlayfs
func mountOverlayFS() {
	dirs := fmt.Sprintf("lowerdir=%s,upperdir=%s,workdir=%s", lowerPath,
		path.Join(rootPath, "upper"), path.Join(rootPath, "work"))
	err := syscall.Mount("overlay", path.Join(rootPath, "merged"), "overlay", 0, dirs)
	HandleErr(err)
}

func DeleteWorkSpace(volume string) {
	mntPath := path.Join(rootPath, "merged")
	// 如果指定了volume则需要umount volume
	// NOTE: 一定要要先 umount volume ，然后再删除目录，否则由于 bind mount 存在，删除临时目录会导致 volume 目录中的数据丢失。
	if len(volume) > 0 {
		_, containerPath, err := volumeExtract(volume)
		HandleErr(err)
		umountVolume(mntPath, containerPath)
	}

	umountOverlayFS(mntPath)
	deleteDirs()
}

func umountOverlayFS(mntPath string) {
	err := syscall.Unmount(mntPath, 0)
	HandleErr(err)
}

func deleteDirs() {
	dirs := []string{
		path.Join(rootPath, "merged"),
		path.Join(rootPath, "upper"),
		path.Join(rootPath, "work"),
	}

	for _, dir := range dirs {
		if err := os.RemoveAll(dir); err != nil {
			logrus.Errorf("Remove dir %s error %v", dir, err)
		}
	}
}
