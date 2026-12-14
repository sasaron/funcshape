package exported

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

func Label(o Order) { // want `Label reads only Order.ID`
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("label")
}
