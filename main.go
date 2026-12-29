package main

import "fmt"

type Hero struct{ 		//соединить структуры вместе
	x, y int
	name string
	damage, health int
	defense string
}

type Monster struct{
	x, y int
	name string
	damage, health, scope int
}



func main() {
	var Geracl Hero = Hero{0,0,"Geraclidian", 100, 1000, "full"}
	fmt.Println(Geracl)

	var Gidra Monster = Monster{5,5,"Gidra_1",100, 100, 100}
	fmt.Println(Gidra)

	
	play()

}

func play() {
	var a [10][10]string

	for i:=0; i<10; i++{
		for j:=0; j<10; j++{
			a[i][j] = "  "
		}
	}

	for i:=0; i<10; i++{
		fmt.Println(a[i])
	}
}
