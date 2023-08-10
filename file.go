package xlog

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"
	"time"

	timestamp "github.com/golang/protobuf/ptypes/timestamp"
	"github.com/prometheus/common/model"
	"github.com/sirupsen/logrus"
)

type FileLog struct {
	entry
	logPath           string
	fileSize          int
	maxRetentionCount int
	lineChan          chan *logrus.Entry
	BatchSize         int
	BatchWait         time.Duration
	hostname          string
	service           string
	data              map[model.LabelName]model.LabelValue
	wg                sync.WaitGroup
	formatter         *LokiFormatter
}

func NewFileLog(logPath string, chanSize int, fileSize int, maxRetentionCount int) (*FileLog, error) {

	fileLog := &FileLog{
		service:           service,
		BatchSize:         chanSize,
		BatchWait:         time.Second * 1,
		lineChan:          make(chan *logrus.Entry, chanSize),
		logPath:           logPath,
		fileSize:          fileSize,
		maxRetentionCount: maxRetentionCount,
		formatter: &LokiFormatter{
			TimestampFormat:  "2006-01-02 15:04:05.000",
			FullTimestamp:    true,
			PadLevelText:     false,
			DisableColors:    false,
			DisableQuote:     true,
			CallerPrettyfier: callerPrettyfier,
		},
	}
	hostname, err := os.Hostname()
	if err != nil {
		return nil, err
	}
	fileLog.hostname = hostname
	_, err = os.Stat(fileLog.logPath)
	if os.IsNotExist(err) {
		err = os.Mkdir(fileLog.logPath, 0755)
		if err != nil {
			return nil, fmt.Errorf("mkdir %s err:%v", fileLog.logPath, err)
		}
	}
	go fileLog.Run()
	return fileLog, nil
}

func (f *FileLog) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (f *FileLog) Fire(entry *logrus.Entry) error {
	f.lineChan <- entry
	return nil
}

func (f *FileLog) Run() {
	var (
		curPktTime  time.Time
		lastPktTime time.Time
		maxWait     = time.NewTicker(f.BatchWait)
		streams     = []*Stream{}
		batchSize   = 0
	)

	defer maxWait.Stop()

	defer func() {
		f.WriteFile(streams)
	}()

	for {
		select {
		case ll, ok := <-f.lineChan:
			if !ok {
				return
			}
			curPktTime = ll.Time
			// guard against entry out of order errors
			if lastPktTime.After(curPktTime) {
				curPktTime = time.Now()
			}
			lastPktTime = curPktTime

			tsNano := curPktTime.UnixNano()
			ts := &timestamp.Timestamp{
				Seconds: tsNano / int64(time.Second),
				Nanos:   int32(tsNano % int64(time.Second)),
			}

			f.entry = entry{model.LabelSet{}, &Entry{Timestamp: ts}}
			// f.entry.labels["app"] = "xcc"
			// f.entry.labels["level"] = model.LabelValue(ll.Level.String())
			// f.entry.labels["hostname"] = model.LabelValue(f.hostname)
			// f.entry.labels["service"] = model.LabelValue(f.service)
			// for key, value := range f.data {
			// 	f.entry.labels[key] = value
			// }
			serialized, err := f.formatter.Format(ll)
			if err != nil {
				f.entry.Entry.Line = ll.Message
			}

			f.entry.Entry.Line = string(serialized)

			if batchSize+len(f.entry.Line) > f.BatchSize {
				f.WriteFile(streams)
				batchSize = 0
				streams = []*Stream{}
			}

			batchSize += len(f.entry.Line)
			stream := &Stream{
				// Labels:  f.entry.labels.String(),
				Entries: []*Entry{f.Entry},
			}
			streams = append(streams, stream)
		case <-maxWait.C:
			if batchSize > 0 {
				f.WriteFile(streams)
				batchSize = 0
				streams = []*Stream{}
			}
		}

	}
}

var file *os.File

func (f *FileLog) WriteFile(streams []*Stream) {
	logbytes := make([]byte, 0)
	for _, stream := range streams {
		// streamBytes, err := json.Marshal(stream)
		// if err != nil {
		// 	fmt.Fprintf(os.Stderr, "%v Marshal err:%v\n", stream, err)
		// }
		logbytes = append(logbytes, []byte(stream.Entries[0].Line)...)
		// logbytes = append(logbytes, '\n')
	}
	now := time.Now()
	fileFullName := fmt.Sprintf("%slog.%s.%s.%s", f.logPath, "xcc", f.service, now.Format("2006-01-02"))
	var err error
	if file == nil {
		file, err = os.OpenFile(fileFullName, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "open file:%s err:%v\n", fileFullName, err)
			return
		}
	}

	_, err = file.Write(logbytes)
	if err != nil {
		fmt.Fprintf(os.Stderr, "write log file:%s err:%v\n", fileFullName, err)
		return
	}
	fileStat, err := file.Stat()
	if err != nil {
		fmt.Fprintf(os.Stderr, "stat file:%s err:%v\n", fileFullName, err)
		return
	}
	if fileStat.Size() > int64(f.fileSize)*1024*1024 {
		newFileFullName := fmt.Sprintf("%slog.%s.%s.%s.%s", f.logPath, "xcc", f.service, now.Format("2006-01-02"), now.Format("15-04-05"))
		err = os.Rename(fileFullName, newFileFullName)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mv file:%s to file:%s err:%v\n", fileFullName, newFileFullName, err)
		} else {
			dirEntrys, err := os.ReadDir(f.logPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "ReadDir:%s err:%v\n", f.logPath, err)
			} else {
				count := 0
				var firstFile fs.FileInfo
				for _, dirEntry := range dirEntrys {
					if strings.HasPrefix(dirEntry.Name(), fmt.Sprintf("log.%s.%s", "xcc", f.service)) {
						count = count + 1
					}
					fileInfo, err := dirEntry.Info()
					if err != nil {
						fmt.Fprintf(os.Stderr, "Info file:%s err:%v\n", dirEntry.Name(), err)
					} else {
						if firstFile == nil || firstFile.ModTime().After(fileInfo.ModTime()) {
							firstFile = fileInfo
						}
					}
				}
				if count > f.maxRetentionCount {
					err = os.Remove(fmt.Sprintf("%s%s", f.logPath, firstFile.Name()))
					if err != nil {
						fmt.Fprintf(os.Stderr, "Remove file:%s err:%v\n", firstFile.Name(), err)
					}
				}
			}
			file, err = os.OpenFile(fileFullName, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0644)
			if err != nil {
				fmt.Fprintf(os.Stderr, "open file:%s err:%v\n", fileFullName, err)
				return
			}
		}
	}
}
