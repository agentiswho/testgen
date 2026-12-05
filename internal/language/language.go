// Package language defines the contract between the engine and language adapters.
package language

type Request struct {
	FilePath, TestName, Comment string
	Options                     map[string]string
	Source                      []byte
	FileExists                  bool
}
type Result struct {
	TestIdentifier string
	Source         []byte
}

// Adapter validates targets and returns complete generated source without writing files.
type Adapter interface {
	ID() string
	Extensions() []string
	ValidateTarget(string) error
	Generate(Request) (Result, error)
}
