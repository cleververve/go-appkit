package flowconf

import (
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

// Workflow represents the CNCF Serverless Workflow structure
type Workflow struct {
	ID          string                 `yaml:"id"`
	Name        string                 `yaml:"name"`
	Version     string                 `yaml:"version"`
	SpecVersion string                 `yaml:"specVersion"`
	Description string                 `yaml:"description"`
	Metadata    map[string]interface{} `yaml:"metadata"`
	Events      []Event                `yaml:"events"`
	Functions   []Function             `yaml:"functions"`
	Extensions  []Extension            `yaml:"extensions"`
	Annotations map[string]interface{} `yaml:"annotations"`
	Start       string                 `yaml:"start"`
	States      []State                `yaml:"states"`
	StateMap    map[string]interface{} `yaml:"-"` // Map of state names to state objects
	Attributes  map[string]interface{} `yaml:"-"` // For x- attributes not defined in struct
}

// Event represents an event definition
type Event struct {
	Name     string                 `yaml:"name"`
	Source   string                 `yaml:"source"`
	Type     string                 `yaml:"type"`
	Metadata map[string]interface{} `yaml:"metadata"`
}

// Function represents a function definition
type Function struct {
	Name      string                 `yaml:"name"`
	Type      string                 `yaml:"type"`
	Operation string                 `yaml:"operation"`
	Metadata  map[string]interface{} `yaml:"metadata,omitempty"`
}

// Extension represents an extension definition
type Extension struct {
	ExtensionID string                 `yaml:"extensionid"`
	Secrets     []Secret               `yaml:"secrets,omitempty"`
	Metadata    map[string]interface{} `yaml:"metadata,omitempty"`
}

// Secret represents a secret definition
type Secret struct {
	Name  string      `yaml:"name"`
	Value interface{} `yaml:"value,omitempty"`
}

// State represents a workflow state
type State struct {
	Name             string                 `yaml:"name"`
	Type             string                 `yaml:"type"`
	OnEvents         []OnEvent              `yaml:"onEvents,omitempty"`
	DataConditions   []DataCondition        `yaml:"dataConditions,omitempty"`
	DefaultCondition *DefaultCondition      `yaml:"defaultCondition,omitempty"`
	Actions          []Action               `yaml:"actions,omitempty"`
	Transition       string                 `yaml:"transition,omitempty"`
	End              bool                   `yaml:"end,omitempty"`
	Attributes       map[string]interface{} `yaml:"-"` // For x- attributes not defined in struct
}

// OnEvent represents an event trigger
type OnEvent struct {
	EventRefs       []string               `yaml:"eventRefs"`
	EventDataFilter EventDataFilter        `yaml:"eventDataFilter"`
	Metadata        map[string]interface{} `yaml:"metadata,omitempty"`
}

// EventDataFilter represents event data filtering
type EventDataFilter struct {
	Data        string `yaml:"data"`
	ToStateData string `yaml:"toStateData"`
}

// DataCondition represents a data-based condition
type DataCondition struct {
	Condition  string `yaml:"condition"`
	Transition string `yaml:"transition"`
}

// DefaultCondition represents a default condition
type DefaultCondition struct {
	Transition string `yaml:"transition"`
}

// Action represents an action within a state
type Action struct {
	Name             string                 `yaml:"name"`
	ActionDataFilter ActionDataFilter       `yaml:"actionDataFilter,omitempty"`
	FunctionRef      FunctionRef            `yaml:"functionRef"`
	Metadata         map[string]interface{} `yaml:"metadata,omitempty"`
}

// ActionDataFilter represents action data filtering
type ActionDataFilter struct {
	ToStateData string `yaml:"toStateData"`
}

// FunctionRef represents a function reference
type FunctionRef struct {
	RefName   string                 `yaml:"refName"`
	Arguments map[string]interface{} `yaml:"arguments,omitempty"`
}

// ParseYAML reads and parses a CNCF Serverless Workflow YAML file
func ParseYAML(filename string) (*Workflow, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return ParseYAMLReader(file)
}

// ParseYAMLReader parses CNCF Serverless Workflow YAML from an io.Reader
func ParseYAMLReader(reader io.Reader) (*Workflow, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	// Extract x- attributes and store them in Attributes field
	attributes := make(map[string]interface{})
	for key, value := range raw {
		if len(key) > 2 && key[0:2] == "x-" {
			attributes[key] = value
			delete(raw, key)
		}
	}

	// Convert the remaining data back to YAML
	remainingData, err := yaml.Marshal(raw)
	if err != nil {
		return nil, err
	}

	var workflow Workflow
	if err := yaml.Unmarshal(remainingData, &workflow); err != nil {
		return nil, err
	}

	// Handle x- attributes in states
	for i := range workflow.States {
		stateAttrs := make(map[string]interface{})
		// We need to re-parse each state to extract x- attributes
		var stateRaw map[string]interface{}
		if err := yaml.Unmarshal(data, &stateRaw); err != nil {
			return nil, err
		}

		if states, ok := stateRaw["states"].([]interface{}); ok && i < len(states) {
			if stateMap, ok := states[i].(map[string]interface{}); ok {
				for key, value := range stateMap {
					if len(key) > 2 && key[0:2] == "x-" {
						stateAttrs[key] = value
					}
				}
			}
		}
		workflow.States[i].Attributes = stateAttrs
	}

	// Create StateMap - map of state names to state objects
	stateMap := make(map[string]interface{})
	for i := range workflow.States {
		stateMap[workflow.States[i].Name] = &workflow.States[i]
	}
	workflow.StateMap = stateMap
	workflow.Attributes = attributes
	return &workflow, nil
}

// ToYAML serializes a Workflow back to YAML format, including x- attributes
func ToYAML(workflow *Workflow) ([]byte, error) {
	// First, marshal the workflow without x- attributes
	data, err := yaml.Marshal(workflow)
	if err != nil {
		return nil, err
	}

	// Unmarshal to a map to add x- attributes
	var result map[string]interface{}
	if err := yaml.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	// Add workflow-level x- attributes
	for key, value := range workflow.Attributes {
		result[key] = value
	}

	// Add state-level x- attributes
	if states, ok := result["states"].([]interface{}); ok {
		for i, state := range states {
			if stateMap, ok := state.(map[string]interface{}); ok {
				// Find the corresponding state in the workflow
				if i < len(workflow.States) {
					for key, value := range workflow.States[i].Attributes {
						stateMap[key] = value
					}
				}
			}
		}
	}

	// Marshal back to YAML
	return yaml.Marshal(result)
}
