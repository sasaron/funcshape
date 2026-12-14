package report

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

func label(o Order) { // want `label reads only Order.ID of the 5 fields of Order; take what it reads instead$`
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("label")
}

type service struct{}

func (service) count(o Order) int { // want `count reads only Order.Lines of the 5 fields of Order`
	n := 0
	for range o.Lines {
		n++
	}
	var tx Tx
	tx.Begin()
	tx.Insert("count")
	tx.Commit()
	audit("count")
	return n
}

type Base struct{ Note string }

type Wide struct {
	Base
	A, B, C int
}

func note(w Wide) { // want `note reads only Wide.Base of the 4 fields of Wide`
	var tx Tx
	tx.Begin()
	tx.Insert(w.Note)
	tx.Commit()
	audit("note")
}

func archive(o Order) { // want `archive reads only Order.Owner of the 5 fields of Order; take what it reads instead \(1 of 1 calls build the Order only to pass it\)`
	var tx Tx
	tx.Begin()
	tx.Insert(o.Owner)
	tx.Commit()
	audit("archive")
}

func archiveOwner(owner string) { archive(Order{Owner: owner}) }

type svc struct{}

func (svc) save(o Order, n int) { // want `save reads only Order.ID of the 5 fields of Order; take what it reads instead \(1 of 2 calls build the Order only to pass it\)`
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("save")
}

// A method expression passes the receiver first.
func saveBoth(o Order) {
	svc.save(svc{}, o, 1)
	svc{}.save(Order{ID: "x"}, 2)
}

type Box[E any] struct {
	A, B, C int
	E       E
}

func second[E any](n int, b Box[E]) { // want `second reads only Box.A of the 4 fields of Box; take what it reads instead \(1 of 1 calls build the Box only to pass it\)`
	var tx Tx
	tx.Begin()
	tx.Insert(string(rune(b.A + n)))
	tx.Commit()
	audit("second")
}

func callSecond() { second[string](1, Box[string]{A: 1}) }

type Envelope struct {
	Order
	X, Y, Z int
}

// e.ID is the Order's field, promoted: it belongs to Order, not to Envelope.
func envelopeID(e Envelope) { // want `envelopeID reads only Envelope.Order of the 4 fields of Envelope`
	var tx Tx
	tx.Begin()
	tx.Insert(e.ID)
	tx.Commit()
}
