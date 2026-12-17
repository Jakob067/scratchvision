package model

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestWriteHeader(t *testing.T) {
	net, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Write(&buf, net.Params()); err != nil {
		t.Fatal(err)
	}
	b := buf.Bytes()
	if string(b[:4]) != "DSKW" || binary.LittleEndian.Uint32(b[4:]) != version || binary.LittleEndian.Uint32(b[8:]) != 8 {
		t.Errorf("header % x", b[:12])
	}
}
