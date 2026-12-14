package files

func inTest(o Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.Owner)
	tx.Commit()
	audit("")
}
