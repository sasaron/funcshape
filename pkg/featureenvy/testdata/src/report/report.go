package report

type Track struct {
	State  string
	ID     string
	Title  string
	Artist string
	Album  string
	Plays  int64
}

type Played struct {
	ID     string
	Title  string
	Artist string
	Plays  int64
}

type Playlist struct {
	Tracks []Track
	Shared bool
}

func (p Playlist) Skipped() []Played { // want `^Skipped reads 5 fields of Track and 1 of Playlist; move it, or the part that reads them, to a method of Track$`
	var out []Played
	for _, t := range p.Tracks {
		if t.State == "skipped" {
			out = append(out, Played{ID: t.ID, Title: t.Title, Artist: t.Artist, Plays: t.Plays})
		}
	}
	return out
}

// last builds a Played from a Track too: reading 3 fields it is not reported, but it makes the conversion in
// Skipped one written twice.
func last(p Playlist) Played {
	t := p.Tracks[len(p.Tracks)-1]
	return Played{ID: t.ID, Artist: t.Artist, Plays: t.Plays}
}

func describe(t Track) string { // want `^describe reads 5 fields of Track; move it, or the part that reads them, to a method of Track$`
	return t.State + t.ID + t.Title + t.Artist + t.Album
}
