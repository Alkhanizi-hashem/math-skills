package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	temp, err := os.ReadFile("data.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	strdata := strings.Split(string(temp), " ")
	var data []float64
	for _, x := range strdata {
		y, err := strconv.ParseFloat(x, 64)
		if err != nil {
			fmt.Println(err)
			return
		}
		d := float64(y)
		data = append(data, d)
	}
	avg := math.Round(Avg(data))
	median := math.Round(Median(data))
	variance := math.Round(Variance(data))
	sd := math.Round(Sd(data))
	fmt.Printf("Average: %g \n", avg)
	fmt.Printf("Median: %g \n", median)
	fmt.Printf("Variance: %g \n", variance)
	fmt.Printf("Standard Deviation: %g \n", sd)
}
