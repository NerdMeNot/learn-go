// The go tool never builds this file: it is in a folder named testdata.
package broken

func init() { thisFunctionDoesNotExist() }
