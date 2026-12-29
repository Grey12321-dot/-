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

	var s string
	gameloop:
		for ;;{
			play(Geracl, Gidra)
			s = ""
			fmt.Scanln(&s)
			switch s{
			case "w":
				Geracl.y--
			case "s":
				Geracl.y++
			case "d":
				Geracl.x++
			case "a":
				Geracl.x--
			default:
				break gameloop
			}

	}
	

}

func play(Gerakl Hero, Gidra Monster) {
	var a [10][10]string

	for i:=0; i<10; i++{
		for j:=0; j<10; j++{
			a[i][j] = "  "
		}
	}

	a[Gerakl.y][Gerakl.x] = "H"
	a[Gidra.y][Gidra.x] = "M"

	for i:=0; i<10; i++{
		fmt.Println(a[i])
	}
}
