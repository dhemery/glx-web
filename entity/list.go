package entity

func filterSlice[S ~[]E, E any](s S, match func(E) bool) S {
	var matches S
	for _, e := range s {
		if match(e) {
			matches = append(matches, e)
		}
	}
	return matches
}
