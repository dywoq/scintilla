// Copyright 2026 dywoq - Apache License 2.0
// https://github.com/dywoq/scintilla

// Package compiledb provides functionality to manage compilation databases
// that corresponds with the following specification:
// https://clang.llvm.org/docs/JSONCompilationDatabase.html
package compiledb

import (
	"encoding/json/v2"
	"os"
)

// Element is a compilation database ([Database]) element. It consists
// of a directory, arguments and a file.
type Element struct {
	Dir       string   `json:"directory"`
	Arguments []string `json:"arguments"`
	File      string   `json:"file"`
}

// Database is a compilation database that consists of its elements
// ([Element]).
type Database struct {
	Elements []*Element
}

// Gen creates destFile, marshals d and writes a supplied output
// to destFile. Returns an error if creating destFile, marshaling d
// and writing the output to destFile failed.
func Gen(d *Database, destFile string) error {
	f, err := os.Create(destFile)
	if err != nil {
		return err
	}
	defer f.Close()

	out, err := json.Marshal(&d.Elements)
	if err != nil {
		return err
	}

	_, err = f.Write(out)
	if err != nil {
		return err
	}

	return nil
}
