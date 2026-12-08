// Package rng provides a tiny, allocation-free, deterministic random source.
//
// Everything in the test source service is derived from seeds built out of
// strings (site slug, date, article number, ...), so the same input always
// produces the same site, article and image — on any machine, on any day.
package rng

// Source is a splitmix64 generator. It is NOT safe for concurrent use; create
// one per unit of work with New.
type Source struct {
	state uint64
}

// New creates a Source seeded from the given parts (FNV-1a over the parts,
// separated by a 0xff byte so ("ab","c") != ("a","bc")).
func New(parts ...string) *Source {
	const (
		offset64 = 14695981039346656037
		prime64  = 1099511628211
	)

	hash := uint64(offset64)

	for _, part := range parts {
		for i := 0; i < len(part); i++ {
			hash ^= uint64(part[i])
			hash *= prime64
		}

		hash ^= 0xff
		hash *= prime64
	}

	return &Source{state: hash}
}

// Uint64 returns the next pseudo random number.
func (s *Source) Uint64() uint64 {
	s.state += 0x9e3779b97f4a7c15
	z := s.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb

	return z ^ (z >> 31)
}

// Intn returns a number in [0, n). It returns 0 when n <= 0.
func (s *Source) Intn(n int) int {
	if n <= 0 {
		return 0
	}

	return int(s.Uint64() % uint64(n))
}

// Range returns a number in [lo, hi].
func (s *Source) Range(lo, hi int) int {
	if hi <= lo {
		return lo
	}

	return lo + s.Intn(hi-lo+1)
}

// Float returns a number in [0, 1).
func (s *Source) Float() float64 {
	return float64(s.Uint64()>>11) / (1 << 53)
}

// Chance returns true with probability p (0..1).
func (s *Source) Chance(p float64) bool {
	return s.Float() < p
}

// Weighted returns an index into weights, picked proportionally to the weight.
func (s *Source) Weighted(weights []int) int {
	total := 0
	for _, w := range weights {
		total += w
	}

	roll := s.Intn(total)

	for i, w := range weights {
		if roll < w {
			return i
		}

		roll -= w
	}

	return len(weights) - 1
}

// Pick returns a random element of items. It panics on an empty slice.
func Pick[T any](s *Source, items []T) T {
	return items[s.Intn(len(items))]
}

// Shuffled returns a deterministic permutation of the first n indexes.
func (s *Source) Shuffled(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}

	for i := n - 1; i > 0; i-- {
		j := s.Intn(i + 1)
		out[i], out[j] = out[j], out[i]
	}

	return out
}
