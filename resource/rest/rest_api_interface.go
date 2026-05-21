package rest

type RestRequest[T any] struct {
	Uri    string
	Entity T
}
