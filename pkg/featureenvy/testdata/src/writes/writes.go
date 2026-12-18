package writes

import "slices"

type Track struct {
	State  string
	ID     string
	Title  string
	Artist string
	Album  string
	Plays  int64
	Notes  []string
}

// fill sets the fields of Track and reads none: filling a struct is not envying it.
func fill(t *Track, state, id, title, artist, album string) {
	t.State = state
	t.ID = id
	t.Title = title
	t.Artist = artist
	t.Album = album
	t.Plays++
	t.Notes = append(t.Notes, "filled")
}

// sorted reads Track only inside the comparator, which belongs beside the sort.
func sorted(tracks []Track) []Track {
	return slices.SortedFunc(slices.Values(tracks), func(x, y Track) int {
		if x.State != y.State || x.ID != y.ID || x.Title != y.Title || x.Artist != y.Artist {
			return 1
		}
		return len(x.Album) - len(y.Album)
	})
}

// key has a type parameter of its own, so it cannot become a method of Track.
func key[T ~string](t Track, prefix T) T {
	return prefix + T(t.State+t.ID+t.Title+t.Artist+t.Album)
}

// written still counts the fields it reads on the right-hand side.
func written(t *Track) { // want `^written reads 5 fields of Track; move it, or the part that reads them, to a method of Track$`
	t.Notes[0] = t.State + t.ID + t.Title + t.Artist + t.Album
}

// queued reads Track in the predicate of slices.ContainsFunc, which is part of what it does.
func queued(tracks []Track, id string) bool { // want `^queued reads 5 fields of Track; move it, or the part that reads them, to a method of Track$`
	return slices.ContainsFunc(tracks, func(t Track) bool {
		return t.ID == id && t.State == "queued" && t.Title != "" && t.Artist != "" && t.Album != ""
	})
}
