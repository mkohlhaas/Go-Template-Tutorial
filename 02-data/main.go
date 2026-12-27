// Step 02: feeding structured data into a template.
package main

import (
	"fmt"
	"os"
	"text/template"
)

type Address struct {
	City string
	Zip  string
}

type User struct {
	Name    string
	Age     int
	Address Address
	Tags    []string
	Meta    map[string]string
	secret  string // unexported: templates cannot read this
}

func render(name, text string, data any) {
	t := template.Must(template.New(name).Parse(text))
	if err := t.Execute(os.Stdout, data); err != nil {
		panic(err)
	}
}

func main() {
	u := User{
		Name:    "Ada",
		Age:     36,
		Address: Address{City: "London", Zip: "SW1A"},
		Tags:    []string{"math", "code"},
		Meta:    map[string]string{"role": "engineer"},
		secret:  "hidden",
	}

	// Dot can be a struct, map, slice, or scalar. Field navigation uses dots.
	// Only exported struct fields are visible to templates.
	const basic = `Name: {{.Name}} ({{.Age}})
City: {{.Address.City}} {{.Address.Zip}}
First tag: {{index .Tags 0}}
Tag count: {{len .Tags}}
Role via dot: {{.Meta.role}}
Role via index: {{index .Meta "role"}}
Missing key (default behavior): {{.Meta.missing}}
Whole struct: {{.}}
`
	render("basic", basic, u)

	// Pointers work transparently: {{.Name}} dereferences automatically.
	render("pointer", "Pointer data: {{.Name}}, city {{.Address.City}}\n", &u)

	// $ always refers to the root data value passed to Execute.
	// Its real power shows up inside with/range scopes (steps 05 and 06).
	render("root", "Root via $: {{$.Name}}\n", u)

	fmt.Println("secret in struct:", u.secret)
}
