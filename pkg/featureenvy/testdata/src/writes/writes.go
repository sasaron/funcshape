package writes

import "slices"

type Action struct {
	Kind     string
	SKUID    string
	SKUCode  string
	LotID    string
	Location string
	Quantity int64
	Notes    []string
}

// fill sets the fields of Action and reads none: filling a struct is not envying it.
func fill(a *Action, kind, sku, code, lot, loc string) {
	a.Kind = kind
	a.SKUID = sku
	a.SKUCode = code
	a.LotID = lot
	a.Location = loc
	a.Quantity++
	a.Notes = append(a.Notes, "filled")
}

// sorted reads Action only inside the comparator, which belongs beside the sort.
func sorted(actions []Action) []Action {
	return slices.SortedFunc(slices.Values(actions), func(x, y Action) int {
		if x.Kind != y.Kind || x.SKUID != y.SKUID || x.SKUCode != y.SKUCode || x.LotID != y.LotID {
			return 1
		}
		return len(x.Location) - len(y.Location)
	})
}

// key has a type parameter of its own, so it cannot become a method of Action.
func key[T ~string](a Action, prefix T) T {
	return prefix + T(a.Kind+a.SKUID+a.SKUCode+a.LotID+a.Location)
}

// written still counts the fields it reads on the right-hand side.
func written(a *Action) { // want `^written reads 5 fields of Action; move it, or the part that reads them, to a method of Action$`
	a.Notes[0] = a.Kind + a.SKUID + a.SKUCode + a.LotID + a.Location
}

// held reads Action in the predicate of slices.ContainsFunc, which is part of what it does.
func held(actions []Action, sku string) bool { // want `^held reads 5 fields of Action; move it, or the part that reads them, to a method of Action$`
	return slices.ContainsFunc(actions, func(a Action) bool {
		return a.SKUID == sku && a.Kind == "hold" && a.SKUCode != "" && a.LotID != "" && a.Location != ""
	})
}
