package main

import "fmt"

type Hero struct{
	name string
	score, health int
	defense string
}

func main() {
	var Geracl Hero = Hero{"Geraclidian", 100, 1000, "full"}
	fmt.Println(Geracl)
}
