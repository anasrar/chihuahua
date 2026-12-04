package fst

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"

	"github.com/anasrar/binarium"
	"github.com/anasrar/chihuahua/next/pkg/baseline"
)

func unmarshal(source string, stream io.ReadSeeker, offset int64, length int64) (*Container, error) {
	if _, err := stream.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}

	container := &Container{
		File: &baseline.File{
			Source: source,
			Offset: offset,
			Length: length,
		},
		Header: &Header{},
		Root:   make([]*Node, 0),
	}

	if err := binarium.UnmarshalWithReader(stream, binary.LittleEndian, container.Header); err != nil {
		return nil, err
	}

	if container.Header.Signature != Signature {
		return nil, fmt.Errorf("FST: signature 0x%X does not match", container.Header.Signature)
	}

	if _, err := stream.Seek(offset+int64(container.Header.NameOffset), io.SeekStart); err != nil {
		return nil, err
	}

	containerNames := make([]byte, container.Header.EntryOffset-container.Header.NameOffset)
	if _, err := stream.Read(containerNames); err != nil {
		return nil, err
	}

	entriesSize := container.File.Length - int64(container.Header.EntryOffset)

	switch {
	case (entriesSize % 8) == 0:
		{
			total := int(entriesSize / 8)
			root, err := unmarshalEntries8(stream, container, containerNames, 0, total, map[int]bool{})
			if err != nil {
				return nil, err
			}

			container.Root = root
		}
	case (entriesSize % 12) == 0:
		{
			total := int(entriesSize / 12)
			root, err := unmarshalEntries12(stream, container, containerNames, 0, total, map[int]bool{})
			if err != nil {
				return nil, err
			}

			container.Root = root
		}
	}

	return container, nil
}

func FromPath(source string, offset int64, length int64) (*Container, error) {
	file, err := os.Open(source)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return unmarshal(source, file, offset, length)
}

func unmarshalEntries8(
	stream io.ReadSeeker,
	container *Container,
	containerNames []byte,
	start int,
	total int,
	active map[int]bool,
) ([]*Node, error) {
	active[start] = true
	defer delete(active, start)

	entries := make([]*Node, 0)

	for index := start; index < total; index++ {
		entryOffset := container.File.Offset +
			int64(container.Header.EntryOffset) +
			int64(index*8)

		if _, err := stream.Seek(entryOffset, io.SeekStart); err != nil {
			return entries, err
		}

		var entry struct {
			Word0 uint32
			Word1 uint32
		}
		if err := binarium.UnmarshalWithReader(
			stream,
			binary.LittleEndian,
			&entry,
		); err != nil {
			return entries, err
		}

		entryType := uint8(entry.Word0 & 0x3)
		switch entryType {
		case 0:
			continue
		case 3:
			return entries, nil

		case 1:
			nameOffset := int(entry.Word0 >> 14)

			nameEnd := nameOffset
			for nameEnd < len(containerNames) && containerNames[nameEnd] != 0 {
				nameEnd++
			}

			name := string(containerNames[nameOffset:nameEnd])

			var children []*Node
			if entry.Word1 == 0x38720000 {
				// Empty directory.
				children = []*Node{}
			} else {
				childOffset := uint64(entry.Word1>>16) * 4
				childIndex := int(childOffset / 8)

				c, err := unmarshalEntries8(
					stream,
					container,
					containerNames,
					childIndex,
					total,
					active,
				)
				if err != nil {
					return nil, err
				}

				children = c
			}

			entries = append(entries, &Node{
				Name:        name,
				Offset:      0,
				Length:      0,
				IsDirectory: true,
				IsFile:      false,
				Children:    children,
			})

		case 2:
			nameOffset := int(entry.Word0 >> 14)

			nameEnd := nameOffset
			for nameEnd < len(containerNames) && containerNames[nameEnd] != 0 {
				nameEnd++
			}

			name := string(containerNames[nameOffset:nameEnd])
			size := int64(entry.Word0 & 0x3ffc)
			offset := int64(entry.Word1 &^ 0x1f)

			entries = append(entries, &Node{
				Name:        name,
				Offset:      offset,
				Length:      size,
				IsDirectory: false,
				IsFile:      true,
				Children:    []*Node{},
			})
		}
	}

	return entries, nil
}

func unmarshalEntries12(
	stream io.ReadSeeker,
	container *Container,
	containerNames []byte,
	start int,
	total int,
	active map[int]bool,
) ([]*Node, error) {
	active[start] = true
	defer delete(active, start)

	entries := make([]*Node, 0)

	for index := start; index < total; index++ {
		entryOffset := container.File.Offset +
			int64(container.Header.EntryOffset) +
			int64(index*12)

		if _, err := stream.Seek(entryOffset, io.SeekStart); err != nil {
			return entries, err
		}

		var entry struct {
			Type  uint8
			Size0 uint8
			Size1 uint8
			Size2 uint8
			Name  uint32
			Value uint32
		}

		if err := binarium.UnmarshalWithReader(
			stream,
			binary.LittleEndian,
			&entry,
		); err != nil {
			return entries, err
		}

		switch entry.Type {
		case 0:
			continue
		case 3:
			return entries, nil

		case 1:
			nameOffset := int(entry.Name)

			nameEnd := nameOffset
			for nameEnd < len(containerNames) && containerNames[nameEnd] != 0 {
				nameEnd++
			}

			name := string(containerNames[nameOffset:nameEnd])
			children := []*Node{}

			if entry.Value != 0 {
				childIndex := int(entry.Value / 12)
				c, err := unmarshalEntries12(
					stream,
					container,
					containerNames,
					childIndex,
					total,
					active,
				)
				if err != nil {
					return nil, err
				}
				children = c
			}

			entries = append(entries, &Node{
				Name:        name,
				Offset:      0,
				Length:      0,
				IsDirectory: true,
				IsFile:      false,
				Children:    children,
			})

		case 2:
			nameOffset := int(entry.Name)

			nameEnd := nameOffset
			for nameEnd < len(containerNames) && containerNames[nameEnd] != 0 {
				nameEnd++
			}

			name := string(containerNames[nameOffset:nameEnd])

			size := uint64(entry.Size0)<<16 |
				uint64(entry.Size1) |
				uint64(entry.Size2)<<8

			entries = append(entries, &Node{
				Name:        name,
				Offset:      int64(entry.Value),
				Length:      int64(size << 4),
				IsDirectory: false,
				IsFile:      true,
				Children:    []*Node{},
			})
		}

	}

	return entries, nil
}
