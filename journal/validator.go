package journal

import (
	"hash/crc32"
)

// ValidateRecord checks the integrity of a record.
func ValidateRecord(data []byte, checksum uint32) bool {
	return crc32.ChecksumIEEE(data) == checksum
}
