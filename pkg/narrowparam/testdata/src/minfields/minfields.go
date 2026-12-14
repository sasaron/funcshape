package minfields

type small struct{ A, B, C int }

type Tx struct{}

func (Tx) Begin()        {}
func (Tx) Insert(string) {}
func (Tx) Commit()       {}

func audit(string) {}

func first(s small) { // want `first reads only small.A of the 3 fields of small`
	var tx Tx
	tx.Begin()
	tx.Insert(string(rune(s.A)))
	tx.Commit()
	audit("first")
}
