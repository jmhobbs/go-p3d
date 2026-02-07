package p3d

import (
	"encoding/binary"
	"fmt"
	"io"
)

type Face struct {
	Vertices []Vertex
	Flags    uint32
	Texture  []byte
	Material []byte
}

func (f *Face) Load(in io.Reader) error {
	var numberOfVertices uint32
	err := binary.Read(in, binary.LittleEndian, &numberOfVertices)
	if err != nil {
		return err
	}

	if numberOfVertices != 3 && numberOfVertices != 4 {
		return fmt.Errorf("unsupported number of face vertices: %d", numberOfVertices)
	}

	for i := range numberOfVertices {
		v := Vertex{}
		err = v.Load(in)
		if err != nil {
			return fmt.Errorf("error loading vertex %d: %w", i, err)
		}
		f.Vertices = append(f.Vertices, v)
	}

	if numberOfVertices == 3 {
		buf := make([]byte, 16)
		_, err = in.Read(buf)
		if err != nil {
			return err
		}
	}

	err = binary.Read(in, binary.LittleEndian, &f.Flags)
	if err != nil {
		return err
	}

	f.Texture, err = readNullTerminatedBytes(in)
	if err != nil {
		return err
	}

	f.Material, err = readNullTerminatedBytes(in)
	if err != nil {
		return err
	}

	return nil
}
