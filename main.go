package main

import "fmt"

func main() {
	fmt.Println(DNAStrand("ATTGC"))
}

func DNAStrand(dna string) string {
	newDna := ""
	for _, char := range dna {
		switch char {
		case 'A':
			newDna += "T"
		case 'T':
			newDna += "A"
		case 'G':
			newDna += "C"
		case 'C':
			newDna += "G"
		}
	}
	return newDna
}
