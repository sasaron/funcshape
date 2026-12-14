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

func describe(a Action) string { // want `^describe reads 5 fields of Action; move it, or the part that reads them, to a method of Action$`
	return a.Kind + a.SKUID + a.SKUCode + a.LotID + a.Location
}
