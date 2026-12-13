//go:build !customenv && !opencvstatic

package cuda

// Changes here should be mirrored in gocv/cgo.go and contrib/cgo.go.

/*
#cgo pkg-config: opencv5
#cgo CXXFLAGS:   --std=c++17 -DNDEBUG
*/
import "C"
