//go:build darwin

package main

/*
Fyne and GLFW each ship Objective-C sources. The Go toolchain adds -lobjc
for every such package, and Apple's linker warns about the repeats.
The flag is accepted by the linker that emits that warning (Xcode 15+).

#cgo LDFLAGS: -Wl,-no_warn_duplicate_libraries
*/
import "C"
