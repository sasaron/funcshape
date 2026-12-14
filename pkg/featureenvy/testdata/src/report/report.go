package report

type Action struct {
	Kind     string
	SKUID    string
	SKUCode  string
	LotID    string
	Location string
	Quantity int64
}

type Moved struct {
	SKUID    string
	SKUCode  string
	LotID    string
	Quantity int64
}

type List struct {
	Actions []Action
	Done    bool
}

func (l List) Unplaced() []Moved { // want `^Unplaced reads 5 fields of Action and 1 of List; move it, or the part that reads them, to a method of Action$`
	var out []Moved
	for _, a := range l.Actions {
		if a.Kind == "pick" {
			out = append(out, Moved{SKUID: a.SKUID, SKUCode: a.SKUCode, LotID: a.LotID, Quantity: a.Quantity})
		}
	}
	return out
}

// last builds a Moved from an Action too: reading 3 fields it is not reported, but it makes the conversion in
// Unplaced one written twice.
func last(l List) Moved {
	a := l.Actions[len(l.Actions)-1]
	return Moved{SKUID: a.SKUID, LotID: a.LotID, Quantity: a.Quantity}
}

func describe(a Action) string { // want `^describe reads 5 fields of Action; move it, or the part that reads them, to a method of Action$`
	return a.Kind + a.SKUID + a.SKUCode + a.LotID + a.Location
}
