package cgo

func label(t Track) string { // want `label reads 5 fields of Track`
	return t.ID + t.Title + t.Artist + t.Album + t.Genre
}
