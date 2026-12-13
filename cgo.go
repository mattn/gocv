//go:build !customenv && !opencvstatic

package gocv

// Changes here should be mirrored in contrib/cgo.go and cuda/cgo.go.

/*
#cgo pkg-config: opencv5
#cgo CXXFLAGS:   --std=c++17 -DNDEBUG
*/
import "C"
