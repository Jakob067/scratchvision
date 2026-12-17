package model

import (
	"bytes"
	"encoding/binary"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"testing"

	"deskwatch/internal/nn"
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

func TestSaveLoad(t *testing.T) {
	net, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	nn.HeInit(net.Params(), rand.New(rand.NewPCG(1, 1)))
	path := filepath.Join(t.TempDir(), "person.model")
	if err := Save(path, net); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range net.Params() {
		if !slices.Equal(p.Value.Data, loaded.Params()[i].Value.Data) {
			t.Fatalf("parameter %d differs after loading", i)
		}
	}
}

func TestReadRejectsBadFiles(t *testing.T) {
	net, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	var good bytes.Buffer
	if err := Write(&good, net.Params()); err != nil {
		t.Fatal(err)
	}
	b := good.Bytes()
	other, err := nn.NewDense(3, 2)
	if err != nil {
		t.Fatal(err)
	}
	var small bytes.Buffer
	if err := Write(&small, other.Params()); err != nil {
		t.Fatal(err)
	}

	tests := map[string][]byte{
		"wrong magic":   append([]byte("NOPE"), b[4:]...),
		"truncated":     b[:len(b)-1],
		"trailing data": append(bytes.Clone(b), 0),
		"other network": small.Bytes(),
		"wrong version": append(append([]byte("DSKW"), 9, 0, 0, 0), b[8:]...),
	}
	for name, data := range tests {
		if err := Read(bytes.NewReader(data), net.Params()); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}
