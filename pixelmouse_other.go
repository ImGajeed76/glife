//go:build !unix

package main

func queryCellPixels() (int, int, bool) { return 0, 0, false }
func enablePixelMouse()                 {}
func disablePixelMouse()                {}
