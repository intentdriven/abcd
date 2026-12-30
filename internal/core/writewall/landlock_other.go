//go:build !(linux && (amd64 || arm64))

package writewall

// landlockWall is none where Landlock's calls are not.
func landlockWall() Wall { return nil }
