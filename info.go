package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path"
	"strings"
	"text/tabwriter"
	"time"
)

const (
	letterBytes = "1234567890"
)

func randStringBytes(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	return string(b)
}

type Info struct {
	Pid         int    `json:"pid"`        // 容器的init进程在宿主机上的 PID
	Id          string `json:"id"`         // 容器Id
	Name        string `json:"name"`       // 容器名
	Command     string `json:"command"`    // 容器内init运行命令
	CreatedTime string `json:"createTime"` // 创建时间
	Status      string `json:"status"`     // 容器的状态
	Volume      string `json:"volume"`
	Ip          string `json:"ip"`
}

const (
	RUNNING = "running"
	STOP    = "stopped"
	Exit    = "exited"
)

const (
	infoLoc  = "/root/my_docker/containers"
	confFile = "conf.json"
	logFile  = "json.log"
)

func RecordContainerInfo(pid int, commands []string, name, id, volume, ip string) error {
	containerInfo := &Info{
		Id:          id,
		Pid:         pid,
		Command:     strings.Join(commands, " "),
		CreatedTime: time.Now().Format("2006-01-02 15:04:05"),
		Status:      RUNNING,
		Name:        name,
		Volume:      volume,
		Ip:          ip,
	}

	jsonBytes, err := json.Marshal(containerInfo)
	if err != nil {
		return err
	}
	// 拼接出存储容器信息文件的路径，如果目录不存在则级联创建
	dirPath := path.Join(infoLoc, id)
	Mkdir(dirPath)
	// 将容器信息写入文件
	fileName := path.Join(dirPath, confFile)
	return os.WriteFile(fileName, jsonBytes, 0666)
}

func GenerateContainerID() string {
	return randStringBytes(10)
}

func DeleteContainerInfo(id string) {
	dirPath := path.Join(infoLoc, id)
	err := os.RemoveAll(dirPath)
	HandleErr(err)
}

func ListContainers() {
	// 读取存放容器信息目录下的所有文件
	files, err := os.ReadDir(infoLoc)
	HandleErr(err)
	containers := make([]*Info, 0)
	for _, file := range files {
		containers = append(containers, getContainerInfo(file))
	}
	// 使用tabwriter.NewWriter在控制台打印出容器信息
	// tabwriter 是引用的text/tabwriter类库，用于在控制台打印对齐的表格
	w := tabwriter.NewWriter(os.Stdout, 12, 1, 3, ' ', 0)
	_, err = fmt.Fprint(w, "ID\tNAME\tIP\tPID\tSTATUS\tCOMMAND\tCREATED\n")
	HandleErr(err)
	for _, item := range containers {
		_, err = fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%s\t%s\n",
			item.Id,
			item.Name,
			item.Ip,
			item.Pid,
			item.Status,
			item.Command,
			item.CreatedTime)
		HandleErr(err)
	}
	err = w.Flush()
	HandleErr(err)
}

func getContainerInfo(file os.DirEntry) *Info {
	// 根据文件名拼接出完整路径
	confFile := path.Join(infoLoc, file.Name(), confFile)
	// 读取容器配置文件
	content, err := os.ReadFile(confFile)
	HandleErr(err)
	info := &Info{}
	err = json.Unmarshal(content, info)
	HandleErr(err)
	return info
}

func logContainer(containerName string) {
	logFileLocation := path.Join(infoLoc, containerName, logFile)
	bs, err := os.ReadFile(logFileLocation)
	HandleErr(err)
	fmt.Println(string(bs))
}

func getInfoByContainerId(containerId string) (*Info, error) {
	configFilePath := path.Join(infoLoc, containerId, confFile)
	contentBytes, err := os.ReadFile(configFilePath)
	if err != nil {
		return nil, err
	}
	containerInfo := &Info{}
	if err = json.Unmarshal(contentBytes, &containerInfo); err != nil {
		return nil, err
	}
	return containerInfo, nil
}
