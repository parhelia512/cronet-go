//go:build darwin && !ios && !with_purego

package test

/*
#cgo LDFLAGS: -framework UniformTypeIdentifiers
*/
import "C"
