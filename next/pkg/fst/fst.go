package fst

import "github.com/anasrar/chihuahua/next/pkg/baseline"

type Node struct {
	Name        string  `json:"name"`
	Offset      int64   `json:"offset"`
	Length      int64   `json:"size"`
	IsDirectory bool    `json:"is_directory"`
	IsFile      bool    `json:"is_file"`
	Children    []*Node `json:"children,omitempty"`
}

type Header struct {
	Signature     uint32  `json:"signature"`
	FormatVersion float32 `json:"format_version"`
	NameOffset    uint32  `json:"name_offset"`
	EntryOffset   uint32  `json:"entry_offset"`
}

type Container struct {
	File   *baseline.File `json:"from"`
	Header *Header        `json:"header" skip:""`
	Root   []*Node        `json:"root" skip:""`
}
