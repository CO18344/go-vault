package goutils

func Filter[T any](items []T, keep func(T) bool) []T {
	ans := []T{}
	for _, val := range items {
		if keep(val) {
			ans = append(ans, val)
		}
	}
	return ans
}

func Map[T any, U any] (items []T, convert func(T) U) []U {
	ans := make([]U, 0, len(items))
	for _, val := range items {
		ans = append(ans, convert(val))
	}
	return ans
}

// comparable allows only types that support the == and != operators.
// any is an alias for interface{}.
func Keys[K comparable, V any](m map[K]V) []K {
	ans := make([]K, 0, len(m))

	for key := range m {
		ans = append(ans, key)
	}

	return ans
}