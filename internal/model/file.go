package model

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"deskwatch/internal/nn"
)

// The file format, all numbers little-endian:
//
//	"DSKW"           4 bytes, marks the file as a deskwatch model
//	version          uint32
//	parameter count  uint32
//	per parameter:   number of dimensions (uint32), the dimensions (uint32
//	                 each), then the values (float64 each)
//
// Storing the shapes lets Read notice when a file does not fit the network,
// instead of silently filling weights with the wrong numbers.
var magic = [4]byte{'D', 'S', 'K', 'W'}

const version = 1

// Write stores the values of params.
func Write(w io.Writer, params []nn.Param) error {
	bw := bufio.NewWriter(w)
	var err error
	put := func(v any) {
		if err == nil {
			err = binary.Write(bw, binary.LittleEndian, v)
		}
	}
	put(magic)
	put(uint32(version))
	put(uint32(len(params)))
	for _, p := range params {
		put(uint32(len(p.Value.Shape)))
		for _, d := range p.Value.Shape {
			put(uint32(d))
		}
		put(p.Value.Data)
	}
	if err == nil {
		err = bw.Flush()
	}
	if err != nil {
		return fmt.Errorf("model: %w", err)
	}
	return nil
}

// Save writes the network's weights to path. It writes a temporary file
// first and renames it, so an interrupted save never leaves half a model.
func Save(path string, net *nn.Network) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".model-*")
	if err != nil {
		return fmt.Errorf("model: %w", err)
	}
	defer os.Remove(tmp.Name()) // fails harmlessly after the rename
	if err := Write(tmp, net.Params()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("model: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("model: %w", err)
	}
	return nil
}

// Read fills params with values from r. The file must hold exactly these
// parameters with exactly these shapes.
func Read(r io.Reader, params []nn.Param) error {
	br := bufio.NewReader(r)
	get := func(v any) error {
		if err := binary.Read(br, binary.LittleEndian, v); err != nil {
			return fmt.Errorf("model: truncated or unreadable file: %w", err)
		}
		return nil
	}
	var m [4]byte
	var ver, count uint32
	for _, v := range []any{&m, &ver, &count} {
		if err := get(v); err != nil {
			return err
		}
	}
	if m != magic {
		return fmt.Errorf("model: not a deskwatch model")
	}
	if ver != version {
		return fmt.Errorf("model: file version %d, want %d", ver, version)
	}
	if int(count) != len(params) {
		return fmt.Errorf("model: file has %d parameters, network has %d", count, len(params))
	}
	for i, p := range params {
		var ndim uint32
		if err := get(&ndim); err != nil {
			return err
		}
		if int(ndim) != len(p.Value.Shape) {
			return fmt.Errorf("model: parameter %d has %d dimensions in the file, %d in the network", i, ndim, len(p.Value.Shape))
		}
		for d, want := range p.Value.Shape {
			var got uint32
			if err := get(&got); err != nil {
				return err
			}
			if int(got) != want {
				return fmt.Errorf("model: parameter %d dimension %d is %d in the file, %d in the network", i, d, got, want)
			}
		}
		if err := get(p.Value.Data); err != nil {
			return err
		}
	}
	if _, err := br.ReadByte(); err != io.EOF {
		return fmt.Errorf("model: unexpected data after the last parameter")
	}
	return nil
}

// Load builds the network and reads its weights from path.
func Load(path string) (*nn.Network, error) {
	net, err := Build()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("model: %w", err)
	}
	defer f.Close()
	if err := Read(f, net.Params()); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return net, nil
}
