package main

import (
	"fmt"
	"path"
	"strings"
	"syscall"
)

const (
	UpperDir = "upper" // 创建在 MergeDir 下的可写层 创建镜像就是把可写层转换为只读层
	WorkDir  = "work"  // 创建在 MergeDir 下的工作目录 给 Overlay 文件系统使用的
)

type Overlay struct {
	MergeDir  string   // 最终工作目录 修改只读目录下的内容会拷贝到 可写目录下修改
	LowerDirs []string // 多个只读目录 必须存在 存在相同文件先传递的覆盖后传递的
}

func NewOverlay(mergeDir string, lowerDirs ...string) *Overlay {
	// 创建相关目录
	Mkdir(mergeDir)
	Mkdir(mergeDir, UpperDir)
	Mkdir(mergeDir, WorkDir)
	return &Overlay{LowerDirs: lowerDirs, MergeDir: mergeDir}
}

// 挂载联合文件系统
func (o *Overlay) Mount() {
	upperDir := path.Join(o.MergeDir, UpperDir)
	workDir := path.Join(o.MergeDir, WorkDir)
	err := syscall.Mount("overlay", o.MergeDir, "overlay", 0,
		fmt.Sprintf("lowerdir=%s,upperdir=%s,workdir=%s", strings.Join(o.LowerDirs, ":"), upperDir, workDir))
	HandleErr(err)
}

// 取消联合文件系统的挂载
func (o *Overlay) Unmount() {
	err := syscall.Unmount(o.MergeDir, 0)
	HandleErr(err)
}
