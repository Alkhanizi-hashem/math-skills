package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	name:=os.Args[1]
	temp, err := os.ReadFile(name)
	if err != nil {
		fmt.Println(err)
		return
	}
	strdata := strings.Split(string(temp), "\n")
	var data []float64
	for _, x := range strdata {
		if x==""{
			continue
		}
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
	fmt.Printf("Average: %d \n", int(avg))
	fmt.Printf("Median: %d \n", int(median))
	fmt.Printf("Variance: %d \n", int(variance))
	fmt.Printf("Standard Deviation: %d \n", int(sd))
}
