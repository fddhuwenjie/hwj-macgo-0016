package repository

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
)

// EncodeSnapshot 编码快照，带版本、长度和校验
func EncodeSnapshot(data interface{}) ([]byte, error) {
	payload, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	checksum := crc32.ChecksumIEEE(payload)
	// 格式：magic(4) + version(1) + length(4) + checksum(4) + payload
	magic := []byte{0x4C, 0x44, 0x47, 0x52} // "LDGR"
	version := byte(1)
	length := uint32(len(payload))
	header := append(magic, version)
	header = append(header, byte(length>>24), byte(length>>16), byte(length>>8), byte(length))
	header = append(header, byte(checksum>>24), byte(checksum>>16), byte(checksum>>8), byte(checksum))
	return append(header, payload...), nil
}

// DecodeSnapshot 解码快照，校验
func DecodeSnapshot(data []byte) (interface{}, error) {
	if len(data) < 13 {
		return nil, fmt.Errorf("invalid snapshot length")
	}
	magic := data[0:4]
	if string(magic) != "LDGR" {
		return nil, fmt.Errorf("invalid magic")
	}
	version := data[4]
	if version != 1 {
		return nil, fmt.Errorf("unsupported version %d", version)
	}
	length := uint32(data[5])<<24 | uint32(data[6])<<16 | uint32(data[7])<<8 | uint32(data[8])
	checksum := uint32(data[9])<<24 | uint32(data[10])<<16 | uint32(data[11])<<8 | uint32(data[12])
	payload := data[13:]
	if uint32(len(payload)) != length {
		return nil, fmt.Errorf("length mismatch")
	}
	if crc32.ChecksumIEEE(payload) != checksum {
		return nil, fmt.Errorf("checksum mismatch")
	}
	var result interface{}
	if err := json.Unmarshal(payload, &result); err != nil {
		return nil, err
	}
	return result, nil
}
