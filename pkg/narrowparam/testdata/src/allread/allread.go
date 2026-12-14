package allread

type Conf struct{ A, B, C, D string }

type Tx struct{}

func (Tx) Begin()        {}
func (Tx) Insert(string) {}
func (Tx) Commit()       {}

func audit(string) {}

func all(c Conf) {
	var tx Tx
	tx.Begin()
	tx.Insert(c.A + c.B + c.C + c.D)
	tx.Commit()
	audit("all")
	audit2()
	audit3()
	audit4()
	audit5()
	audit6()
	audit7()
	audit8()
	audit9()
	audit10()
	audit11()
	audit12()
}

func audit8()  {}
func audit9()  {}
func audit10() {}
func audit11() {}
func audit12() {}

func three(c Conf) { // want `three reads only Conf.A and Conf.B and Conf.C of the 4 fields of Conf`
	var tx Tx
	tx.Begin()
	tx.Insert(c.A + c.B + c.C)
	tx.Commit()
	audit("three")
	audit2()
	audit3()
	audit4()
	audit5()
	audit6()
	audit7()
}

func audit2() {}
func audit3() {}
func audit4() {}
func audit5() {}
func audit6() {}
func audit7() {}
