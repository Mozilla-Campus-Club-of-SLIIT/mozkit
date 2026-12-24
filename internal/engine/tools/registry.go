package tools

type Argument struct {
	Name   string
	IsPath bool
}

type Tool struct {
	Arguments []Argument
	MinArgs   int
	MaxArgs   int

	SupportSudo bool

	Validate func(args []string) error

	Run func(args []string, sudo *SudoSession) (string, error)
}
