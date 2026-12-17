//go:build linux
// +build linux

package fixtures

import _ "embed"

/*
#cgo CFLAGS: -O2
#include <stdlib.h>
*/
import "C"

//go:embed data2.txt
var embedded2 string

type A struct{}

func (a A) privateA() {}
func (a A) PublicA()  {}

type B struct{}

func (b B) PrivateB() {}
func (b B) PublicB()  {}

type T[P any] struct{}

func (t T[P]) PrivateGeneric() {}
func (t T[P]) PublicGeneric()  {}

var InitVar2 = 42

func init() {} // anchorA
func init() {} // anchorB
