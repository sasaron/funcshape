package dep

type Step interface {
	Run() (struct{}, error)
}

type Doer[T any] interface{ Do(T) (struct{}, error) }

func RunDoer[T any, X Doer[T]](x X) { _, _ = x.Do(*new(T)) }
