package maxread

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

func both(o Order) { // want `both reads only Order.ID and Order.Owner of the 5 fields of Order`
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Insert(o.Owner)
	tx.Commit()
	audit("a")
	audit2()
	audit3()
	audit4()
}

func audit2() {}
func audit3() {}
func audit4() {}
