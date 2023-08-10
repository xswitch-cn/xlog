package xlog

import (
	"testing"
	"time"
)

func BaseInit() {
	Name("testservice")
	SetLevel("trace")
	SetLogFile("/tmp/log/:10:3")

}

func TestLog(t *testing.T) {
	BaseInit()
	for i := 0; i < 200000; i++ {
		Debugf("i:%d test log", i)
	}

	time.Sleep(time.Second * 10)
}

func BenchmarkLog(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Infof("i:%d test log", i)
	}
}
