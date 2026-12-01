package randname_test

import (
	"fmt"
	"log"

	"github.com/marstr/randname"
)

func ExampleAdjNoun_Generate() {
	var generator randname.AdjNoun
	name, err := generator.Generate()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(name)
}

func ExampleGenerate() {
	name, err := randname.Generate()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(name)
}

func ExampleGeneratePascalCase() {
	name, err := randname.GeneratePascalCase()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(name)
}

func ExampleGenerateCamelCase() {
	name, err := randname.GenerateCamelCase()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(name)
}

func ExampleGenerateHyphened() {
	name, err := randname.GenerateHyphened()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(name)
}

func ExampleAdjNoun_GeneratePascalCase() {
	var generator randname.AdjNoun
	name, err := generator.GeneratePascalCase()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(name)
}

func ExampleAdjNoun_GenerateCamelCase() {
	var generator randname.AdjNoun
	name, err := generator.GenerateCamelCase()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(name)
}

func ExampleAdjNoun_GenerateHyphened() {
	var generator randname.AdjNoun
	name, err := generator.GenerateHyphened()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(name)
}
