package main

import (
	"golang.org/x/sys/windows"
	"io/fs"
	"os"
)

func singleLink(r *os.Root, p string, _ fs.FileInfo) bool {
	f, e := r.Open(p)
	if e != nil {
		return false
	}
	defer f.Close()
	var info windows.ByHandleFileInformation
	return windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info) == nil && info.NumberOfLinks == 1
}
