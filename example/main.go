package main

import "xswitch.cn/core/xlog"

func log2() {
	xlog.Debug("debug+++=")
	xlog.Info("debug+++=")
	xlog.Errorf("debug+++=")
}

func log() {
	xlog.Debug("debug+++=")
	xlog.Info("debug+++=")
	xlog.Errorf("debug+++=")
	log2()
}

func main() {
	xlog.Name("xcc")
	log()
	return
}
