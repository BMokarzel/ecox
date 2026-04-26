package node

type NodeLocation struct {
	Service     string
	FilePath    string
	StartLine   int
	EndLine     int
	StartColumn int
	EndColumn   int
}
