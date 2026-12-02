package lsm

// Bloom is a Bloom filter: "definitely not present" or "maybe present".
// Size it from the expected item count n and target false-positive rate p:
//
//	bits m = ceil(-n * ln(p) / (ln 2)^2),  hashes k = round(m/n * ln 2)
//
// Derive k hash values from two base hashes (Kirsch–Mitzenmacher: h1 + i*h2), e.g. FNV-64a split in halves.
type Bloom struct {
	// TODO: your fields
}

// NewBloom sizes a filter for n items at false-positive rate p (0 < p < 1, n >= 1).
func NewBloom(n int, p float64) *Bloom {
	// TODO: implement
	return &Bloom{}
}

func (b *Bloom) Add(key []byte) {
	// TODO: implement
}

// MayContain never returns false for an added key.
func (b *Bloom) MayContain(key []byte) bool {
	// TODO: implement
	return false
}

// MarshalBinary / UnmarshalBloom let you store the filter inside an SSTable file.
func (b *Bloom) MarshalBinary() ([]byte, error) {
	// TODO: implement
	return nil, nil
}

func UnmarshalBloom(data []byte) (*Bloom, error) {
	// TODO: implement
	return &Bloom{}, nil
}
