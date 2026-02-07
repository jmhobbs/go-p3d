package p3d

import (
	"encoding/binary"
	"io"
)

type Vertex struct {
	PointIndex   uint32
	NormalsIndex uint32
	U            float32
	V            float32
}

func (v *Vertex) Load(in io.Reader) error {
	err := binary.Read(in, binary.LittleEndian, &v.PointIndex)
	if err != nil {
		return err
	}
	err = binary.Read(in, binary.LittleEndian, &v.NormalsIndex)
	if err != nil {
		return err
	}
	err = binary.Read(in, binary.LittleEndian, &v.U)
	if err != nil {
		return err
	}
	return binary.Read(in, binary.LittleEndian, &v.V)
}
