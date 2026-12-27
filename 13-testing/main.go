// Step 13: run the sample report through the renderer.
package main

import "fmt"

func main() {
	t, err := newReportTemplate()
	if err != nil {
		panic(err)
	}
	out, err := render(t, sampleReport())
	if err != nil {
		panic(err)
	}
	fmt.Print(out)
}
