package main

import (
	"os"
	"path"
)

func HandleErr(err error) {
	if err != nil {
		panic(err)
	}
}

func Mkdir(paths ...string) {
	temp := path.Join(paths...)
	if _, err := os.Stat(temp); !os.IsNotExist(err) {
		return
	}
	err := os.MkdirAll(temp, 0777)
	HandleErr(err)
}
