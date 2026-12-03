package main

import (
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
	"github.com/xeipuuv/gojsonschema"
)

func main() {
	schemaBytes, err := os.ReadFile("./json-filter.schema.json")
	if err != nil {
		panic(err)
	}

	// Valid
	filterValidBytes, err := os.ReadFile("./filter-valid.yml")
	if err != nil {
		panic(err)
	}

	var selectionFilterValid map[string]any
	if err := yaml.Unmarshal(filterValidBytes, &selectionFilterValid); err != nil {
		panic(err)
	}
	///////////////////

	// Invalid
	filterInvalidBytes, err := os.ReadFile("./filter-invalid.yml")
	if err != nil {
		panic(err)
	}

	var selectionFilterInvalid map[string]any
	if err := yaml.Unmarshal(filterInvalidBytes, &selectionFilterInvalid); err != nil {
		panic(err)
	}
	///////////////////

	{
		fmt.Println("//////// Valid filter")
		schemaLoader := gojsonschema.NewBytesLoader(schemaBytes)
		documentLoader := gojsonschema.NewGoLoader(selectionFilterValid["advancedSelectionFilter"])

		result, err := gojsonschema.Validate(schemaLoader, documentLoader)
		if err != nil {
			panic(err)
		}

		if result.Valid() {
			fmt.Println("All valid!")
		} else {
			fmt.Printf("%+v", result.Errors())
		}
	}

	{
		fmt.Println("\n//////// Invalid filter")
		schemaLoader := gojsonschema.NewBytesLoader(schemaBytes)
		documentLoader := gojsonschema.NewGoLoader(selectionFilterInvalid["advancedSelectionFilter"])

		result, err := gojsonschema.Validate(schemaLoader, documentLoader)
		if err != nil {
			panic(err)
		}

		if result.Valid() {
			fmt.Println("All valid!")
		} else {
			fmt.Printf("%+v", result.Errors())
		}
	}
}
