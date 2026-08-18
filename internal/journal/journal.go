package journal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// FileJournal 写前日志
type FileJournal struct {
	mu      sync.Mutex
	dir     string
	file    *os.File
	writer  *bufio.Writer
	seq     int64
}

func NewFileJournal(dir string) (*FileJournal, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "journal.log")
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &FileJournal{
		dir:    dir,
		file:   f,
		writer: bufio.NewWriter(f),
	}, nil
}

// Append 追加一条日志记录
func (j *FileJournal) Append(entry interface{}) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.seq++
	record := struct {
		Seq   int64       `json:"seq"`
		Entry interface{} `json:"entry"`
	}{
		Seq:   j.seq,
		Entry: entry,
	}
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if _, err := j.writer.Write(data); err != nil {
		return err
	}
	return j.writer.Flush()
}

func (j *FileJournal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file != nil {
		if err := j.writer.Flush(); err != nil {
			return err
		}
		return j.file.Close()
	}
	return nil
}

// 为了满足接口，添加简单示例方法
func (j *FileJournal) GetPath() string {
	return filepath.Join(j.dir, "journal.log")
}

func (j *FileJournal) String() string {
	return fmt.Sprintf("FileJournal{dir:%s, seq:%d}", j.dir, j.seq)
}
