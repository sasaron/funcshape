package passes

import "strings"

type Input struct {
	UserID string
	Region string
	TeamID string
	Limit  int
	After  string
	Note   string
}

type rule struct{}

func field(name string, v any) rule { return rule{} }

func all(rules ...rule) error { return nil }

// validate hands each field of Input to a check as it is: it wires the input into the checks.
func validate(in Input) error {
	return all(
		field("user_id", in.UserID),
		field("region", in.Region),
		field("team_id", &in.TeamID),
		field("limit", in.Limit),
		field("after", (in.After)),
	)
}

// key computes with the fields before handing the result on.
func key(in Input) string { // want `^key reads 5 fields of Input; move it, or the part that reads them, to a method of Input$`
	return join(in.UserID+in.Region, in.TeamID+in.After, string(rune(in.Limit)))
}

func join(parts ...string) string { return parts[0] }

// trimmed hands the fields to the standard library, which computes with them.
func trimmed(in Input) Input { // want `^trimmed reads 5 fields of Input; move it, or the part that reads them, to a method of Input$`
	return Input{UserID: strings.TrimSpace(in.UserID), Region: strings.TrimSpace(in.Region), TeamID: strings.TrimSpace(in.TeamID), After: strings.TrimSpace(in.After), Note: strings.TrimSpace(in.Note)}
}
