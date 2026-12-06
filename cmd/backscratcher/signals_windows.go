package main

// ignoreBrokenPipe does nothing on Windows, where a write to a broken pipe returns an error.
func ignoreBrokenPipe() {}
