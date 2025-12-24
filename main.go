package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
)

// Updating files in-place can lead to data corruption if the process is interrupted.
// This method violates atomicity and durability
// Writes directly to the target file
func SaveData1(path string, data []byte) error {
	fp, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, os.FileMode(0644))
	if err != nil {
		return err
	}
	defer fp.Close()
	_, err = fp.Write(data)
	if err != nil {
		return err
	}
	return fp.Sync()
	// Flush the file system's in-memory copy of recently written data to disk.
}

// Atomic renaming
// readers-writer atomic but not power-loss atomic
// Writes to a temporary file and then renames it to the target file
func SaveData2(path string, data []byte) error {
	tmp := fmt.Sprintf("%s.tmp.%d", path, rand.Int())
	fp, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, os.FileMode(0644))
	if err != nil {
		return err
	}
	if _, err := fp.Write(data); err != nil {
		return err
	}
	if err = fp.Sync(); err != nil {
		return err
	}
	err = os.Rename(tmp, path)
	dirPath := filepath.Dir(path)
	dir, err := os.Open(dirPath)

	defer func() {
		fp.Close()
		dir.Close()
		if err != nil {
			os.Remove(tmp)
		}
	}()

	if err != nil {
		return err
	}
	if err = dir.Sync(); err != nil {
		return err
	}
	return err
}

func main() {
	data := "Hello, World!"
	// err := SaveData1("./db.txt", []byte(data))
	err := SaveData2("./db.txt", []byte(data))
	if err != nil {
		panic(err)
	}
}
