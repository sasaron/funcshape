package dep

type Step interface {
	Run() (struct{}, error)
}
