package main

import (
	"xlog/example/mylog"

	"github.com/xswitch-cn/xlog"
	//"xswitch.cn/core/xlog/example/mylog"
)

func log2() {
	xlog.Name("XCC")
	xlog.Debug("Debug+++=")
	xlog.Info("Info+++=")
	xlog.Errorf("Errorf+++=")
	xlog.Trace("Trace+++=")
	mylog.Log3()
}

func log() {
	xlog.Debug("Debug+++=")
	xlog.Info("Info+++=")
	xlog.Errorf("Errorf+++=")
	xlog.Trace("Trace+++=")
	xlog.Warn("Warn+++=")

	log2()
}

func main() {
	log()
	mylog.Log3()
	return
}
