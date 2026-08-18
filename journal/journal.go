package journal

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"os"
)

// Journal represents a write-ahead log.
type Journal struct {
	file *os.File
}

// Open opens or creates a journal file.
func Open(path string) (*Journal, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	return &Journal{file: f}, nil
}

// Close closes the journal file.
func (j *Journal) Close() error {
	return j.file.Close()
}

// Append writes a record with length and checksum.
func (j *Journal) Append(data []byte) error {
	// format: [length uint32][crc32 uint32][data]
	length := uint32(len(data))
	checksum := crc32.ChecksumIEEE(data)
	buf := make([]byte, 8+len(data))
	binary.BigEndian.PutUint32(buf[0:4], length)
	binary.BigEndian.PutUint32(buf[4:8], checksum)
	copy(buf[8:], data)
	if _, err := j.file.Write(buf); err != nil {
		return err
	}
	return j.file.Sync()
}

// ReadAll reads valid records from the journal.
func (j *Journal) ReadAll() ([][]byte, error) {
	if _, err := j.file.Seek(0, 0); err != nil {
		return nil, err
	}
	var records [][]byte
	for {
		header := make([]byte, 8)
		n, err := j.file.Read(header)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}
		if n < 8 {
			// truncated header, stop
			break
		}
		length := binary.BigEndian.Uint32(header[0:4])
		checksum := binary.BigEndian.Uint32(header[4:8])
		if length > 10*1024*1024 { // sanity limit 10MB
			return nil, fmt.Errorf("record too large: %d", length)
		}
		data := make([]byte, length)
		if _, err := j.file.Read(data); err != nil {
			return nil, err
		}
		if crc32.ChecksumIEEE(data) != checksum {
			// corrupted record, stop reading (tail truncation allowed)
			break
		}
		records = append(records, data)
	}
	return records, nil
}

// TruncateTail truncates the journal to the last valid record boundary.
func (j *Journal) TruncateTail() error {
	records, err := j.ReadAll()
	if err != nil {
		return err
	}
	// compute valid length
	var offset int64
	for _, rec := range records {
		offset += int64(8 + len(rec))
	}
	return j.file.Truncate(offset)
}
