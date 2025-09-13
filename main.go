package main

import (
	"os"

	"github.com/sirupsen/logrus"
	"github.com/urfave/cli"
)

// https://github.com/lixd/mydocker

func main() {
	app := cli.NewApp()
	app.Name = "my_docker"
	app.Usage = `my_docker is a simple container runtime implementation.
			   The purpose of this project is to learn how docker works and how to write a docker by ourselves
			   Enjoy it, just for fun.`
	app.Commands = []cli.Command{
		initCommand,
		runCommand,
		// commit 因该只打包可写层元数据信息保存其只读层
		listCommand,
		logCommand,
		// exec 需要是 C 实现
		stopCommand,
		removeCommand,
		bridgeCommand,
	}
	app.Before = func(context *cli.Context) error {
		logrus.SetFormatter(&logrus.JSONFormatter{})
		logrus.SetOutput(os.Stdout)
		return nil
	}
	if err := app.Run(os.Args); err != nil {
		logrus.Fatal(err)
	}
}
