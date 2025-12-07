package utils

func NewList[T any](obj T) []T {
	return []T{obj}
}

func Any[T any](collection []T, predicate func(T) bool) bool {
	if collection == nil {
		return false
	}
	for _, item := range collection {
		if predicate(item) {
			return true
		}
	}
	return false
}

func AnyNonEmpty[T any](collection []T) bool {
	return collection != nil && len(collection) > 0
}

func Empty[T any](collection []T, predicate func(T) bool) bool {
	return !Any(collection, predicate)
}

func EmptyOrNil[T any](collection []T) bool {
	return !AnyNonEmpty(collection)
}
