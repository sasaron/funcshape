package skip

type Action struct {
	Kind     string
	SKUID    string
	SKUCode  string
	LotID    string
	Location string
	Quantity int64
}

type Order struct {
	ID     string
	Owner  string
	Status string
	Total  int64
}

type Plan struct {
	A, B string
}

type Note struct {
	C, D string
}

type Tag struct {
	E, F string
}

type Slot struct {
	G, H string
}

// Four fields: fewer than min-foreign-fields.
func fewFields(a Action) string {
	return a.Kind + a.SKUID + a.SKUCode + a.LotID
}

type List struct {
	Actions []Action
	Name    string
	Owner   string
	Status  string
}

// Three of its own among eight fields read: the receiver's share is not below a third.
func (l List) ownShare() string {
	a := l.Actions[0]
	return l.Name + l.Owner + a.Kind + a.SKUID + a.SKUCode + a.LotID + a.Location
}

// Fields of four types: more providers than max-providers.
func spread(p Plan, n Note, t Tag, s Slot) string {
	return p.A + p.B + n.C + n.D + t.E + t.F + s.G + s.H
}

func audit(string)  {}
func store(string)  {}
func notify(string) {}
func trace(string)  {}
func flush()        {}
func lock()         {}

// Five fields of Action among eleven members touched: Action holds less than half.
func wire(a Action) {
	lock()
	audit(a.Kind + a.SKUID)
	store(a.SKUCode + "/")
	notify(a.LotID + "/")
	trace(a.Location + "/")
	flush()
}

// A comparator belongs beside the sort.
func byLocation(a, b Action) int {
	if a.Location+a.SKUID+a.LotID < b.Location+b.SKUCode+b.Kind {
		return -1
	}
	return 1
}

// A constructor takes its parameters as a struct.
func newOrder(a Action) Order {
	return Order{ID: a.Kind + a.SKUID, Owner: a.SKUCode, Status: a.LotID + a.Location}
}

// The function reads the fields only through a method of Action.
func (a Action) key() string { return a.Kind + a.SKUID + a.SKUCode + a.LotID + a.Location }

func keyOf(a Action) string { return a.key() }
