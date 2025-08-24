package flowconf

import (
	"testing"
)

func TestParseYAML(t *testing.T) {
	workflow, err := ParseYAML("example.yaml")
	if err != nil {
		t.Fatalf("Failed to parse YAML: %v", err)
	}

	// Test basic workflow properties
	if workflow.ID != "my-workflow-3-copy" {
		t.Errorf("Expected ID 'my-workflow-3-copy', got '%s'", workflow.ID)
	}

	if workflow.Name != "My workflow 3 copy" {
		t.Errorf("Expected Name 'My workflow 3 copy', got '%s'", workflow.Name)
	}

	if workflow.Version != "1.0" {
		t.Errorf("Expected Version '1.0', got '%s'", workflow.Version)
	}

	if workflow.SpecVersion != "0.8" {
		t.Errorf("Expected SpecVersion '0.8', got '%s'", workflow.SpecVersion)
	}

	// Test events
	if len(workflow.Events) != 1 {
		t.Errorf("Expected 1 event, got %d", len(workflow.Events))
	} else {
		event := workflow.Events[0]
		if event.Name != "whatsappWebhook" {
			t.Errorf("Expected event name 'whatsappWebhook', got '%s'", event.Name)
		}
		if event.Source != "/aa957e42-c802-4f0f-9efa-fd1394c3afbc" {
			t.Errorf("Expected event source '/aa957e42-c802-4f0f-9efa-fd1394c3afbc', got '%s'", event.Source)
		}
		if event.Type != "com.whatsapp.inbound" {
			t.Errorf("Expected event type 'com.whatsapp.inbound', got '%s'", event.Type)
		}
	}

	// Test functions
	if len(workflow.Functions) != 3 {
		t.Errorf("Expected 3 functions, got %d", len(workflow.Functions))
	} else {
		func1 := workflow.Functions[0]
		if func1.Name != "qdrantSearch" {
			t.Errorf("Expected function name 'qdrantSearch', got '%s'", func1.Name)
		}
		if func1.Type != "rest" {
			t.Errorf("Expected function type 'rest', got '%s'", func1.Type)
		}

		func2 := workflow.Functions[1]
		if func2.Name != "openaiChat" {
			t.Errorf("Expected function name 'openaiChat', got '%s'", func2.Name)
		}

		func3 := workflow.Functions[2]
		if func3.Name != "whatsappSendText" {
			t.Errorf("Expected function name 'whatsappSendText', got '%s'", func3.Name)
		}
	}

	// Test extensions
	if len(workflow.Extensions) != 1 {
		t.Errorf("Expected 1 extension, got %d", len(workflow.Extensions))
	} else {
		extension := workflow.Extensions[0]
		if extension.ExtensionID != "workflow.secrets" {
			t.Errorf("Expected extension ID 'workflow.secrets', got '%s'", extension.ExtensionID)
		}
		if len(extension.Secrets) != 7 {
			t.Errorf("Expected 7 secrets, got %d", len(extension.Secrets))
		}
	}

	// Test annotations
	if workflow.Annotations["defaultReply"] != "You can only send text messages" {
		t.Errorf("Expected defaultReply annotation, got %v", workflow.Annotations["defaultReply"])
	}

	// Test start state
	if workflow.Start != "OnInbound" {
		t.Errorf("Expected start state 'OnInbound', got '%s'", workflow.Start)
	}

	// Test states
	if len(workflow.States) != 5 {
		t.Errorf("Expected 5 states, got %d", len(workflow.States))
	}

	// Test x- attributes handling
	// Note: The example YAML doesn't have workflow-level x- attributes,
	// only state-level x- attributes, so workflow.Attributes should be empty
	t.Logf("Workflow-level x- attributes count: %d", len(workflow.Attributes))

	// Test state x- attributes
	onInboundState := workflow.States[0]
	if len(onInboundState.Attributes) == 0 {
		t.Error("Expected OnInbound state to have x- attributes, but none found")
	} else {
		xUI, exists := onInboundState.Attributes["x-ui"]
		if !exists {
			t.Error("Expected x-ui attribute in OnInbound state")
		}
		t.Logf("x-ui attribute: %v", xUI)
	}

	// Test StateMap
	if len(workflow.StateMap) != 5 {
		t.Errorf("Expected StateMap to have 5 entries, got %d", len(workflow.StateMap))
	}

	// Test accessing states via StateMap
	if onInboundState, exists := workflow.StateMap["OnInbound"]; !exists {
		t.Error("Expected OnInbound state in StateMap")
	} else {
		// Verify it's the correct type
		if state, ok := onInboundState.(*State); ok {
			if state.Name != "OnInbound" {
				t.Errorf("Expected state name 'OnInbound', got '%s'", state.Name)
			}
		} else {
			t.Error("StateMap entry is not of type *State")
		}
	}

	t.Logf("Workflow parsed successfully with %d x- attributes", len(workflow.Attributes))
	for key, value := range workflow.Attributes {
		t.Logf("x- attribute: %s = %v", key, value)
	}

	t.Logf("StateMap contains %d states:", len(workflow.StateMap))
	for name, state := range workflow.StateMap {
		t.Logf("  %s: %v", name, state)
	}
}

func TestParseYAML_InvalidFile(t *testing.T) {
	_, err := ParseYAML("nonexistent.yaml")
	if err == nil {
		t.Error("Expected error for non-existent file, but got none")
	}
}

func TestToYAML(t *testing.T) {
	// Parse the example YAML
	workflow, err := ParseYAML("example.yaml")
	if err != nil {
		t.Fatalf("Failed to parse YAML: %v", err)
	}

	// Serialize back to YAML
	yamlData, err := ToYAML(workflow)
	if err != nil {
		t.Fatalf("Failed to serialize to YAML: %v", err)
	}

	// Basic validation that we got some YAML data
	if len(yamlData) == 0 {
		t.Error("Expected non-empty YAML data")
	}

	t.Logf("Serialized YAML length: %d bytes", len(yamlData))
	t.Logf("First 200 chars of serialized YAML:\n%s", string(yamlData[:200]))
}
