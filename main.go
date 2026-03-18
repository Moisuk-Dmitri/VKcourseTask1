package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() {
	out := os.Stdout
	if !(len(os.Args) == 2 || len(os.Args) == 3) {
		panic("usage go run main.go . [-f]")
	}
	path := os.Args[1]
	printFiles := len(os.Args) == 3 && os.Args[2] == "-f"
	err := dirTree(out, path, printFiles)
	if err != nil {
		panic(err.Error())
	}
}

func dirTree(out io.Writer, path string, printFiles bool) error {
	files, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	if !printFiles {
		dirs := make([]os.DirEntry, 0)
		for _, file := range files {
			if file.IsDir() {
				dirs = append(dirs, file)
			}
		}
		files = dirs
	}

	for index, file := range files {
		isLast := index == len(files)-1
		err := printFile(out, file, []bool{}, isLast)
		if err != nil {
			return err
		}

		if file.IsDir() {
			err := subDirTree(out, filepath.Join(path, file.Name()), printFiles, []bool{!isLast})
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func subDirTree(out io.Writer, path string, printFiles bool, parentLevels []bool) error {
	files, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	if !printFiles {
		dirs := make([]os.DirEntry, 0)
		for _, file := range files {
			if file.IsDir() {
				dirs = append(dirs, file)
			}
		}
		files = dirs
	}

	for index, file := range files {
		isLast := index == len(files)-1
		err := printFile(out, file, parentLevels, isLast)
		if err != nil {
			return err
		}

		if file.IsDir() {
			childLevels := make([]bool, len(parentLevels))
			copy(childLevels, parentLevels)
			childLevels = append(childLevels, !isLast)

			err := subDirTree(out, filepath.Join(path, file.Name()), printFiles, childLevels)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func printFile(out io.Writer, file os.DirEntry, parentLevel []bool, isLast bool) error {
	fileInfo, err := file.Info()
	if err != nil {
		return err
	}

	for _, parentExists := range parentLevel {
		if parentExists {
			fmt.Fprint(out, "│	")
		} else {
			fmt.Fprint(out, "	")
		}
	}

	if isLast {
		fmt.Fprint(out, "└───")
	} else {
		fmt.Fprint(out, "├───")
	}

	if fileInfo.IsDir() {
		fmt.Fprintf(out, "%s\n", fileInfo.Name())
	} else {
		if fileInfo.Size() != 0 {
			fmt.Fprintf(out, "%s (%db)\n", fileInfo.Name(), fileInfo.Size())
		} else {
			fmt.Fprintf(out, "%s (empty)\n", fileInfo.Name())
		}
	}

	return nil
}
