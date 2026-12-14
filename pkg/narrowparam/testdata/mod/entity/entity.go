package entity

type Order struct {
	ID     string
	Owner  string
	Status string
	Lines  []string
}
