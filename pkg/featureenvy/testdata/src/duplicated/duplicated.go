// Package duplicated converts one type into others of its package, once or more than once.
package duplicated

// Entry is an entry of a timesheet.
type Entry struct {
	Task     string
	Hours    int
	Rate     int
	Billable bool
	Note     string
}

// Charge is the entry once it is billed.
type Charge struct {
	Task     string
	Hours    int
	Rate     int
	Billable bool
	Note     string
	ID       int
}

// Row is a line of an export.
type Row struct {
	Task     string
	Hours    int
	Rate     int
	Billable bool
	Note     string
}

// bill builds a Charge from the entry, as split does again: reported.
func bill(charges []Charge, e Entry) []Charge { // want `bill reads 5 fields of Entry`
	return append(charges, Charge{Task: e.Task, Hours: e.Hours, Rate: e.Rate, Billable: e.Billable, Note: e.Note, ID: len(charges)})
}

// split builds Charges from the entry too.
func split(e Entry, n int) []Charge { // want `split reads 5 fields of Entry`
	out := make([]Charge, 0, n)
	for i := range n {
		out = append(out, Charge{Task: e.Task, Hours: e.Hours / n, Rate: e.Rate, Billable: e.Billable, Note: e.Note, ID: i})
	}
	return out
}

// export is the only conversion of an Entry into a Row: skipped unless conversions is on.
func export(e Entry) Row {
	return Row{Task: e.Task, Hours: e.Hours, Rate: e.Rate, Billable: e.Billable, Note: e.Note}
}

// keys builds a key of its own type twice: a type declared in a function is not a conversion of the package.
func keys(entries []Entry) map[string]bool {
	type key struct {
		task, note string
		rate       int
		billable   bool
	}
	seen := map[key]bool{}
	for _, e := range entries {
		seen[key{e.Task, e.Note, e.Rate, e.Billable}] = e.Hours > 0
	}
	out := map[string]bool{}
	for _, e := range entries {
		if seen[key{e.Task, e.Note, e.Rate, e.Billable}] {
			out[e.Task] = true
		}
	}
	return out
}
