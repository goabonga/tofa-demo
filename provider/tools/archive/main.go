// SPDX-License-Identifier: MIT
// Copyright (c) 2026 Chris <goabonga@pm.me>

// Command archive puts each program in its archive, and writes the sums of the archives,
// with the names that the registries of providers expect. The same programs always give
// the same archives.
//
//	archive PROGRAMS ARCHIVES VERSION PLATFORM...
//
// The program for linux_amd64 is PROGRAMS/linux_amd64/terraform-provider-demo_vVERSION.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const name = "terraform-provider-demo"

func main() {
	if len(os.Args) < 5 {
		log.Fatal("usage: archive PROGRAMS ARCHIVES VERSION PLATFORM...")
	}
	if err := write(os.Args[1], os.Args[2], os.Args[3], os.Args[4:]); err != nil {
		log.Fatal(err)
	}
}

func write(programs, archives, version string, platforms []string) error {
	if err := os.MkdirAll(archives, 0o755); err != nil {
		return err
	}
	var sums strings.Builder
	for _, platform := range platforms {
		program := name + "_v" + version
		content, err := os.ReadFile(filepath.Join(programs, platform, program))
		if err != nil {
			return err
		}
		archive, err := pack(program, content)
		if err != nil {
			return err
		}
		file := fmt.Sprintf("%s_%s_%s.zip", name, version, platform)
		if err := os.WriteFile(filepath.Join(archives, file), archive, 0o644); err != nil {
			return err
		}
		fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(archive), file)
	}
	return os.WriteFile(filepath.Join(archives, fmt.Sprintf("%s_%s_SHA256SUMS", name, version)), []byte(sums.String()), 0o644)
}

func pack(program string, content []byte) ([]byte, error) {
	header := &zip.FileHeader{Name: program, Method: zip.Deflate, Modified: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)}
	header.SetMode(0o755)
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	file, err := writer.CreateHeader(header)
	if err != nil {
		return nil, err
	}
	if _, err := file.Write(content); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return archive.Bytes(), nil
}
