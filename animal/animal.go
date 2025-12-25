package animal

import "fmt"

type Animal interface {
	Sound() string
}

func MakeSound(a Animal) {
	fmt.Println(a.Sound())
}

type cat string

func NewCat() cat {
	return cat("")
}

func (cat) Sound() string {
	return "Meow"
}

type dog string

func NewDog() dog {
	return dog("")
}

func (dog) Sound() string {
	return "Woof"
}

type dragon func() string

func NewDragon() dragon {
	return func() string { return "grr" }
}

func (d dragon) Sound() string {
	return d()
}
