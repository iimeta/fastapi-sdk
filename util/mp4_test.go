package util

import (
	"encoding/binary"
	"testing"
)

func mp4Box(name string, body []byte) []byte {
	return append(append(binary.BigEndian.AppendUint32(nil, uint32(len(body)+8)), name...), body...)
}

func TestMp4Seconds(t *testing.T) {

	mvhd := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(make([]byte, 12), 1000), 5040)
	moov := mp4Box("moov", mp4Box("mvhd", mvhd))
	file := append(append(mp4Box("ftyp", []byte("isom")), mp4Box("mdat", make([]byte, 100))...), moov...)

	if got := Mp4Seconds(file); got != 5.04 {
		t.Fatalf("got %v", got)
	}

	// 截断或不是视频的内容不能崩溃
	for i := range file {
		_ = Mp4Seconds(file[:i])
	}

	if got := Mp4Seconds([]byte("not a video, just some text")); got != 0 {
		t.Fatalf("got %v", got)
	}
}
