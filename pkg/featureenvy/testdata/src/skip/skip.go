package skip

type Track struct {
	State  string
	ID     string
	Title  string
	Artist string
	Album  string
	Plays  int64
}

type Entry struct {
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
func fewFields(t Track) string {
	return t.State + t.ID + t.Title + t.Artist
}

type Playlist struct {
	Tracks []Track
	Name   string
	Owner  string
	Status string
}

// Three of its own among eight fields read: the receiver's share is not below a third.
func (p Playlist) ownShare() string {
	t := p.Tracks[0]
	return p.Name + p.Owner + t.State + t.ID + t.Title + t.Artist + t.Album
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

// Five fields of Track among eleven members touched: Track holds less than half.
func wire(t Track) {
	lock()
	audit(t.State + t.ID)
	store(t.Title + "/")
	notify(t.Artist + "/")
	trace(t.Album + "/")
	flush()
}

// A comparator belongs beside the sort.
func byAlbum(a, b Track) int {
	if a.Album+a.ID+a.Artist < b.Album+b.Title+b.State {
		return -1
	}
	return 1
}

// A constructor takes its parameters as a struct.
func newEntry(t Track) Entry {
	return Entry{ID: t.State + t.ID, Owner: t.Title, Status: t.Artist + t.Album}
}

// The function reads the fields only through a method of Track.
func (t Track) key() string { return t.State + t.ID + t.Title + t.Artist + t.Album }

func keyOf(t Track) string { return t.key() }
