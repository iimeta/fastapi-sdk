package util

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"

	serrors "github.com/iimeta/fastapi-sdk/v2/errors"
)

func TestRecvEnd(t *testing.T) {

	for data, closed := range map[string]bool{
		"data: {}\n\ndata: [DONE]\n\n": false,
		"data: {}\n\ndata: [DONE]":     false, // 末尾没有换行
		"data: {}\n\n":                 true,
		"":                             true,
	} {
		stream := &StreamReader{reader: bufio.NewReader(strings.NewReader(data)), emptyMessagesLimit: 300}

		var err error
		for err == nil {
			_, err = stream.Recv()
		}

		if !errors.Is(err, io.EOF) || errors.Is(err, serrors.ErrStreamClosed) != closed {
			t.Errorf("%q: %v", data, err)
		}
	}
}
