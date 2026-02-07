package p3d

import (
	"encoding/binary"
	"fmt"
	"io"
)

type Selection struct {
	lod                    *LOD
	Name                   string
	SelectedWeightedPoints []uint32
	SelectedFaces          []uint32
}

func NewSelection(lod *LOD, name string) *Selection {
	return &Selection{
		lod: lod,
	}
}

func (s *Selection) Load(in io.Reader) error {
	var numberOfBytes uint32
	err := binary.Read(in, binary.LittleEndian, &numberOfBytes)
	if err != nil {
		return err
	}

	if len(s.lod.Points)+len(s.lod.Faces) != int(numberOfBytes) {
		return fmt.Errorf("mismatch between number of points and faces in LOD and selection: %d vs %d\n", len(s.lod.Points)+len(s.lod.Faces), numberOfBytes)
	}

	// TODO: Use this to select the points
	buf := make([]byte, numberOfBytes)
	_, err = in.Read(buf)
	if err != nil {
		return err
	}

	return nil
}
