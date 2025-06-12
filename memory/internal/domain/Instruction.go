package domain

type Instruction struct {
	LineNumber int
	Operation  string
	Args       []string
}
