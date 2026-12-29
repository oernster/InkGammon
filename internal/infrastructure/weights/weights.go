// Package weights holds the network the computer judges with, as the command train wrote it. It was taught on
// nothing but games the app played against itself.
package weights

import _ "embed" // the network

// File is its file, in the form the network package tells of.
//
//go:embed gammon.net
var File []byte
