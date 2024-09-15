package main

import (
	"math"
	"sort"
)

func Avg(numb []float64) float64 {

	if len(numb) == 0 {
		return 0
	}
	total := 0.0
	for _, x := range numb {
		total += x
	}
	return total / float64(len(numb))
}

func Median(numb []float64) float64 {
	if len(numb) == 0 {
		return 0
	}
	sort.Float64s(numb)
	h := len(numb) - 1
	if len(numb)%2 == 0 {

		return ((numb[h/2] + numb[(h/2)+1]) / 2)
	}
	return numb[h]
}

func Variance(numb []float64) float64 {
	if len(numb) == 0 {
		return 0
	}
	avg := Avg(numb)
	sum := 0.0
	for _, x := range numb {
		diff := x - avg
		sum += diff * diff
	}
	return sum / float64(len(numb))
}

func Sd(numb []float64) float64 {
	return math.Sqrt(Variance(numb))
}
