package api

/*
#include <stdlib.h>
*/
import "C"
import (
	"errors"
	"unsafe"
)

func MallocScalar[T int | int8 | int16 | int32 | int64 | float64 | bool | byte](v T) (ptr unsafe.Pointer, free func(), err error) {
	size := C.size_t(unsafe.Sizeof(v))

	ptr = C.malloc(size)
	if ptr == nil {
		return nil, nil, errors.New("malloc failed")
	}

	*(*T)(ptr) = v

	return ptr, func() {
		C.free(ptr)
	}, nil
}

func MallocSlice[T any](src []T) (ptr unsafe.Pointer, free func(), err error) {
	if len(src) == 0 {
		return nil, func() {}, nil
	}

	elemSize := unsafe.Sizeof(src[0])
	size := C.size_t(uintptr(len(src)) * elemSize)

	ptr = C.malloc(size)
	if ptr == nil {
		return nil, nil, errors.New("malloc failed")
	}

	dst := unsafe.Slice((*T)(ptr), len(src))
	copy(dst, src)

	return ptr, func() {
		C.free(ptr)
	}, nil
}
