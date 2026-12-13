package indirect

import "mid"

type saver struct{}

func (saver) Save() (struct{}, error) { return struct{}{}, nil }

func register() { mid.Register(saver{}) }
