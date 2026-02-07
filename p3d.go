package p3d

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

type P3D struct {
	LODs    []LOD
	Version uint32
}

func (p *P3D) Load(in io.Reader) error {
	buf := make([]byte, 4)
	_, err := in.Read(buf)
	if err != nil {
		return err
	}
	if !bytes.Equal(buf, []byte{'M', 'L', 'O', 'D'}) {
		return errors.New("not an MLOD file")
	}

	err = binary.Read(in, binary.LittleEndian, &p.Version)
	if err != nil {
		return err
	}

	var numLods uint32
	err = binary.Read(in, binary.LittleEndian, &numLods)
	if err != nil {
		return err
	}

	for i := range numLods {
		lod := LOD{}
		err = lod.Load(in)
		if err != nil {
			return fmt.Errorf("error loading LOD %d: %w", i, err)
		}
		p.LODs = append(p.LODs, lod)
	}

	return nil
}
