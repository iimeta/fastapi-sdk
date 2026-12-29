package util

import (
	"encoding/binary"
)

// Mp4Seconds 从 MP4/MOV 文件头(moov/mvhd)读取播放秒数, 无法识别时返回 0
func Mp4Seconds(data []byte) float64 {

	mvhd := findMp4Box(findMp4Box(data, "moov"), "mvhd")

	var timescale, duration uint64

	switch {
	case len(mvhd) >= 20 && mvhd[0] == 0:
		timescale, duration = uint64(binary.BigEndian.Uint32(mvhd[12:])), uint64(binary.BigEndian.Uint32(mvhd[16:]))
	case len(mvhd) >= 32 && mvhd[0] == 1:
		timescale, duration = uint64(binary.BigEndian.Uint32(mvhd[20:])), binary.BigEndian.Uint64(mvhd[24:])
	}

	if timescale == 0 {
		return 0
	}

	return float64(duration) / float64(timescale)
}

func findMp4Box(data []byte, name string) []byte {

	for len(data) >= 8 {

		size, header := uint64(binary.BigEndian.Uint32(data)), uint64(8)

		switch size {
		case 0: // 直到文件末尾
			size = uint64(len(data))
		case 1: // 64 位长度
			if len(data) < 16 {
				return nil
			}
			size, header = binary.BigEndian.Uint64(data[8:]), 16
		}

		if size < header || size > uint64(len(data)) {
			return nil
		}

		if string(data[4:8]) == name {
			return data[header:size]
		}

		data = data[size:]
	}

	return nil
}
