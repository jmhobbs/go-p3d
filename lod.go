package p3d

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

type LOD struct {
	VersionMajor uint32
	VersionMinor uint32
	Points       []Point
	Faces        []Face
	Selections   []Selection
	Resolution   float32
}

func (l *LOD) Load(in io.Reader) error {
	buf := make([]byte, 4)
	_, err := in.Read(buf)
	if err != nil {
		return err
	}
	if !bytes.Equal(buf, []byte{'P', '3', 'D', 'M'}) {
		return fmt.Errorf("unsupported LOD format: %s", string(buf))
	}

	err = binary.Read(in, binary.LittleEndian, &l.VersionMajor)
	if err != nil {
		return err
	}

	err = binary.Read(in, binary.LittleEndian, &l.VersionMinor)
	if err != nil {
		return err
	}

	var (
		numberOfPoints      uint32
		numberOfFaceNormals uint32
		numberOfFaces       uint32
	)

	err = binary.Read(in, binary.LittleEndian, &numberOfPoints)
	if err != nil {
		return err
	}

	err = binary.Read(in, binary.LittleEndian, &numberOfFaceNormals)
	if err != nil {
		return err
	}

	err = binary.Read(in, binary.LittleEndian, &numberOfFaces)
	if err != nil {
		return err
	}

	// drop "unknown flag bits" - unused
	_, err = in.Read(buf)
	if err != nil {
		return err
	}

	for i := range numberOfPoints {
		p := Point{}
		err = p.Load(in)
		if err != nil {
			return fmt.Errorf("error loading Point %d: %w", i, err)
		}
		l.Points = append(l.Points, p)
	}

	// TODO: Do something with these
	// it's three float32's
	var fnBuf = make([]byte, 12)
	for i := range numberOfFaceNormals {
		_, err = in.Read(fnBuf)
		if err != nil {
			return fmt.Errorf("error loading Face Normal %d: %w", i, err)
		}
	}

	for i := range numberOfFaces {
		f := Face{}
		err = f.Load(in)
		if err != nil {
			return fmt.Errorf("error loading Face %d: %w", i, err)
		}
		l.Faces = append(l.Faces, f)
	}

	_, err = in.Read(buf)
	if err != nil {
		return err
	}
	if !bytes.Equal(buf, []byte{'T', 'A', 'G', 'G'}) {
		return fmt.Errorf("not a tagg section: %s", string(buf))
	}

	for {
		// Active, always 1
		active := make([]byte, 1)
		_, err = in.Read(active)
		if err != nil {
			return err
		}

		taggName, err := readNullTerminatedBytes(in)
		if err != nil {
			return err
		}
		// if it does not start with #, it is a named selection
		// https://community.bistudio.com/wiki/P3D_Named_Selections
		if taggName[0] != '#' {
			s := NewSelection(l, string(taggName))
			err = s.Load(in)
			if err != nil {
				return err
			}
			l.Selections = append(l.Selections, *s)
			continue
		}

		var numberOfBytes uint32
		err = binary.Read(in, binary.LittleEndian, &numberOfBytes)
		if err != nil {
			return err
		}

		if bytes.Equal(taggName, []byte{'#', 'E', 'n', 'd', 'O', 'f', 'F', 'i', 'l', 'e', '#'}) {
			break
		}

		// TODO: Use Tagg Data
		data := make([]byte, numberOfBytes)
		_, err = in.Read(data)
		if err != nil {
			return err
		}
	}

	return binary.Read(in, binary.LittleEndian, &l.Resolution)
}

func readNullTerminatedBytes(in io.Reader) ([]byte, error) {
	var (
		result []byte
		err    error
	)
	buf := make([]byte, 1)
	for {
		_, err = in.Read(buf)
		if err != nil {
			return nil, err
		}
		if buf[0] == 0 {
			break
		}
		result = append(result, buf[0])
	}

	return result, nil
}
