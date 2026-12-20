package main

// The first line has a space after //, so it is an ordinary comment, not a directive.
// go:generate echo this never runs

//go:generate echo file=$GOFILE package=$GOPACKAGE line=$GOLINE arch=$GOARCH
