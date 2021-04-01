package xlog

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"github.com/sirupsen/logrus"
)

func Benchmark(b *testing.B) {
	f := &TextFormatter{
		TimestampFormat: "2006-01-02 15:04:05.000",
		FullTimestamp:   true,
		PadLevelText:    false,
		DisableColors:   false,
		DisableQuote:    true,
		ForceColors:     true,
	}

	entry := logrus.NewEntry(nil)
	entry.Buffer = &bytes.Buffer{}
	entry.Level = logrus.DebugLevel
	entry.Message = strings.Repeat("0123456789", 100)
	x, _ := f.Format(entry)
	fmt.Printf("%s", x)
	for i := 0; i < b.N; i++ {
		x, _ = f.Format(entry)
	}
}
