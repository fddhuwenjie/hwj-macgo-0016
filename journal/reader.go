package journal

import (
	"encoding/binary"
	"io"
)

// RecordReader reads records sequentially.
type RecordReader struct {
	r io.Reader
}

// NewRecordReader creates a reader.
func NewRecordReader(r io.Reader) *RecordReader {
	return &RecordReader{r: r}
}

// Next reads the next record.
func (rr *RecordReader) Next() ([]byte, error) {
	header := make([]byte, 8)
	if _, err := io.ReadFull(rr.r, header); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(header[0:4])
	checksum := binary.BigEndian.Uint32(header[4:8])
	data := make([]byte, length)
	if _, err := io.ReadFull(rr.r, data); err != nil {
		return nil, err
	}
	if !ValidateRecord(data, checksum) {
		return nil, ErrCorruptRecord
	}
	return data, nil
}

var ErrCorruptRecord = io.ErrUnexpectedEOF
