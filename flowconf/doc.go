// Package flowconf provides functionality to parse CNCF Serverless Workflow YAML files
// into Go structs. It handles both standard workflow elements and custom x- attributes
// that are commonly used for extensions and custom metadata.
//
// The package extracts x- attributes (like x-ui) and stores them in separate
// Attributes maps instead of creating special fields for each custom attribute.
//
// Example usage:
//
//	workflow, err := flowconf.ParseYAML("workflow.yaml")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Access standard workflow properties
//	fmt.Printf("Workflow ID: %s\n", workflow.ID)
//	fmt.Printf("Workflow Name: %s\n", workflow.Name)
//
//	// Access x- attributes
//	if xUI, exists := workflow.States[0].Attributes["x-ui"]; exists {
//	    fmt.Printf("x-ui attribute: %v\n", xUI)
//	}
package flowconf
