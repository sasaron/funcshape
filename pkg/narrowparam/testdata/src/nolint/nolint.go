package nolint

type Order struct {
	ID       string
	Owner    string
	Status   string
	Lines    []string
	internal string
}

type Tx struct{}

func (Tx) Begin()        {}
func (Tx) Insert(string) {}
func (Tx) Commit()       {}

func audit(string) {}

func label(o Order) { //nolint:narrowparam // kept on purpose
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("label")
}
