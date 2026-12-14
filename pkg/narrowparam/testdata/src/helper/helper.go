package helper

type Order struct {
	ID       string
	Owner    string
	Status   string
	Lines    []string
	internal string
}

type Tx struct{}

func (Tx) Begin() {}

// A function that mostly touches the Order answers a question about it.
func isOpen(o Order) bool { return o.Status == "open" }

func linesOf(o Order, tx Tx) []string {
	tx.Begin()
	return o.Lines
}
