//go:build linux
// +build linux

package fixtures

import _ "embed"

/*
#cgo CFLAGS: -O2
#include <stdlib.h>
*/
import "C"

//go:embed data1.txt
var embedded1 string

type A struct{}

func (a A) PublicA()  {}
func (a A) privateA() {}

type B struct{}

func (b B) PublicB()  {}
func (b B) privateB() {}

type T[P any] struct{}

func (t T[P]) PublicGeneric() {}

var InitVar1 = 123

func init() {
	// anchor 1
}

func init() {
	// anchor 2
}
