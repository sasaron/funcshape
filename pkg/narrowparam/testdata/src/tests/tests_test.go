package tests

func inTest(o Order) { // want `inTest reads only Order.ID`
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("")
}
