package types

// CurrentFormat is the currently used format for snapshots. Snapshots using the same format
// must be identical across all nodes for a given height, so this must be bumped when the binary
// snapshot output changes.
// Format 4 uses the Go 1.27 DEFLATE writer. Format 3 has the same decoded records.
const CurrentFormat uint32 = 4
