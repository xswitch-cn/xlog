package main

import (
	"xswitch.cn/core/xlog"
	"xswitch.cn/core/xlog/example/mylog"
)

func log2() {
	xlog.Name("xcc")
	xlog.Debug("log2 debug+++=")
	xlog.Info("log2 debug+++=")
	xlog.Errorf("log2 debug+++=")
	mylog.Log3()
}

func log() {
	xlog.Debug("debug+++=")
	xlog.Info("debug+++=")
	xlog.Errorf("debug+++=")
	log2()
}

func main() {
	log()
	mylog.Log3()
	return
}
