package api

import "github.com/microsoft/typescript-go/external/vfs"

type APIHost interface {
	FS() vfs.FS
	DefaultLibraryPath() string
	GetCurrentDirectory() string
}
