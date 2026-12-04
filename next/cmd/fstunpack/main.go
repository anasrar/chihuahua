package main

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"

	"github.com/anasrar/chihuahua/next/internal/utils"
	"github.com/anasrar/chihuahua/next/pkg/afs"
	"github.com/anasrar/chihuahua/next/pkg/fst"
	"github.com/anasrar/chihuahua/next/pkg/iso"
	"github.com/spf13/cobra"
)

var (
	PathISO    string
	Offset     int64
	Length     int64
	PathOutput string

	Version string
)

func walk(pathISO, pathOutput string, children []*fst.Node, afsContainer *afs.Container, depth int, parents []string) {
	for _, c := range children {
		fmt.Printf(
			"%s%s",
			strings.Repeat("  ", depth),
			c.Name,
		)
		fmt.Println()

		if c.IsDirectory {
			parents = append(parents, c.Name)
		}

		if c.IsFile {
			if err := utils.Dump(
				pathISO,
				afsContainer.File.Offset+int64(afsContainer.Entries[c.Offset].Offset),
				c.Length,
				filepath.Join(
					pathOutput,
					filepath.Join(parents...),
					c.Name),
			); err != nil {
				log.Fatal(err)
			}
		}

		walk(pathISO, pathOutput, c.Children, afsContainer, depth+1, parents)

		if c.IsDirectory {
			parents = parents[:len(parents)-1]
		}
	}
}

var cmd = &cobra.Command{
	Use:     "fstunpack",
	Short:   "Unpack Content From FST and AFS inside PS2 ISO",
	Version: Version,
	Run: func(cmd *cobra.Command, args []string) {
		isoContainer, err := iso.FromPath(PathISO, Offset, Length)
		if err != nil {
			log.Fatal(err)
		}

		var fstNode *iso.Node = nil
		var afsNode *iso.Node = nil

		for _, child := range isoContainer.Image.Root.Children {
			switch child.Name {
			case "GodHand.fst":
				fstNode = child
			case "_data.afs":
				afsNode = child
			}
		}

		if fstNode == nil || afsNode == nil {
			log.Fatalf("fstunpack: FST or AFS not found on ISO")
		}

		fstContainer, err := fst.FromPath(PathISO, fstNode.Offset, fstNode.Length)
		if err != nil {
			log.Fatal(err)
		}

		afsContainer, err := afs.FromPath(PathISO, afsNode.Offset, afsNode.Length)
		if err != nil {
			log.Fatal(err)
		}

		walk(PathISO, PathOutput, fstContainer.Root, afsContainer, 0, []string{})
	},
}

func init() {
	cmd.Flags().StringVarP(&PathISO, "iso", "i", "", "path to ISO")
	cmd.MarkFlagsOneRequired("iso")

	cmd.Flags().Int64VarP(&Offset, "offset", "s", 0, "offset to ISO")
	cmd.Flags().Int64VarP(&Length, "length", "l", 0, "length of ISO")
	cmd.MarkFlagsRequiredTogether("offset", "length")

	cmd.Flags().StringVarP(&PathOutput, "output", "o", "./output", "path to output")
}

func main() {
	cmd.Execute()
}
