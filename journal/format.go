package journal

import (
	"encoding/binary"
	"hash/crc32"
	"io"
)

// RecordHeader is the fixed header for a journal record.
type RecordHeader struct {
	Length   uint32
	Checksum uint32
}

// WriteRecord writes a single record to w.
func WriteRecord(w io.Writer, data []byte) error {
	header := make([]byte, 8)
	binary.BigEndian.PutUint32(header[0:4], uint32(len(data)))
	binary.BigEndian.PutUint32(header[4:8], crc32Checksum(data))
	if _, err := w.Write(header); err != nil {
		return err
	}
	_, err := w.Write(data)
	return err
}

// crc32Checksum used to avoid import cycle.
func crc32Checksum(data []byte) uint32 {
	return crc32.ChecksumIEEE(data)
}
