package p3d

import (
	"encoding/binary"
	"io"
)

type Point struct {
	X     float32
	Y     float32
	Z     float32
	Flags uint32
}

func (p *Point) Load(in io.Reader) error {
	err := binary.Read(in, binary.LittleEndian, &p.X)
	if err != nil {
		return err
	}
	err = binary.Read(in, binary.LittleEndian, &p.Y)
	if err != nil {
		return err
	}
	err = binary.Read(in, binary.LittleEndian, &p.Z)
	if err != nil {
		return err
	}
	err = binary.Read(in, binary.LittleEndian, &p.Flags)
	return err
}
