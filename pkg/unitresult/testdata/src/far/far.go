package far

type Saver interface{ Save() (struct{}, error) }
