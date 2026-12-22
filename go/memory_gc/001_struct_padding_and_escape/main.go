package main

import (
	"fmt"
	"unsafe"
)

type Record struct {
	Active    bool
	ID        int64
	Priority  uint8
	CreatedAt int64
	Deleted   bool
	Region    uint16
	Score     float64
	Flag      bool
}

type Header struct {
	Version uint16
	Flags   uint16
	Length  uint32
}

func ParseHeaderHeap(buf []byte) (*Header, error) {
	if len(buf) < 8 {
		return nil, fmt.Errorf("short buffer: %d", len(buf))
	}
	h := &Header{
		Version: uint16(buf[0])<<8 | uint16(buf[1]),
		Flags:   uint16(buf[2])<<8 | uint16(buf[3]),
		Length:  uint32(buf[4])<<24 | uint32(buf[5])<<16 | uint32(buf[6])<<8 | uint32(buf[7]),
	}
	return h, nil
}

func ParseHeaderOptimized(buf []byte, dst *Header) error {
	// TODO: заполните dst без аллокации Header в куче
	return nil
}

func FormatMetricSlow(name string, v int64) []byte {
	return []byte(fmt.Sprintf("%s=%d", name, v))
}

func FormatMetricFast(dst []byte, name string, v int64) []byte {
	// TODO: сформируйте "<name>=<v>" в dst без fmt.Sprintf и лишних аллокаций
	return dst
}

func main() {
	fmt.Println("Record size:", unsafe.Sizeof(Record{}))

	buf := []byte{0, 1, 0, 2, 0, 0, 0, 128}
	var h Header
	if err := ParseHeaderOptimized(buf, &h); err != nil {
		fmt.Println("parse err:", err)
	}
	fmt.Printf("header: %+v\n", h)

	out := make([]byte, 0, 64)
	out = FormatMetricFast(out, "requests", 42)
	fmt.Println("metric:", string(out))
}
