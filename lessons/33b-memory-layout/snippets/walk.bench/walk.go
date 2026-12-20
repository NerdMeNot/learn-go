package walk

type Parcel struct {
	Weight           int64
	Fragile, Express bool
}

func SumValues(ps []Parcel) (total int64) {
	for i := range ps {
		total += ps[i].Weight
	}
	return total
}

func SumPointers(ps []*Parcel) (total int64) {
	for _, p := range ps {
		total += p.Weight
	}
	return total
}
