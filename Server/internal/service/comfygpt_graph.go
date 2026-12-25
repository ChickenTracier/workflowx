package service

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"wf-server/internal/dto"
)

func inputSpec(def dto.ComfyNodeDefinition, name string) ([]json.RawMessage, bool) {
	for _, section := range []string{"required", "optional"} {
		if raw, ok := def.Input[section][name]; ok {
			var spec []json.RawMessage
			if json.Unmarshal(raw, &spec) == nil && len(spec) > 0 {
				return spec, true
			}
		}
	}
	return nil, false
}

func inputType(spec []json.RawMessage) string {
	var name string
	if json.Unmarshal(spec[0], &name) == nil {
		return name
	}
	return "COMBO"
}

func comboChoices(spec []json.RawMessage) []any {
	var choices []any
	if len(spec) == 0 {
		return nil
	}
	_ = json.Unmarshal(spec[0], &choices)
	if len(choices) == 0 && len(spec) > 1 {
		var options struct {
			Options []any `json:"options"`
		}
		_ = json.Unmarshal(spec[1], &options)
		choices = options.Options
	}
	return choices
}

func normalizedFileBase(value string) string {
	value = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "\\", "/"))
	if index := strings.LastIndex(value, "/"); index >= 0 {
		value = value[index+1:]
	}
	return value
}

var modelFileExtensions = []string{
	".safetensors", ".ckpt", ".pt", ".pth", ".bin", ".sft", ".onnx", ".gguf",
}

func isModelFileName(value string) bool {
	for _, extension := range modelFileExtensions {
		if strings.HasSuffix(value, extension) {
			return true
		}
	}
	return false
}

// installedChoice maps a missing filename to the downloader's
// "<file_id>-<name>" install, preferring the highest file id.
func installedChoice(choices []any, value any) (any, bool) {
	wanted, ok := value.(string)
	if !ok {
		return nil, false
	}
	wantedBase := normalizedFileBase(wanted)
	if !isModelFileName(wantedBase) {
		return nil, false
	}
	bestID := int64(-1)
	var best any
	for _, choice := range choices {
		candidate, ok := choice.(string)
		if !ok {
			continue
		}
		base := normalizedFileBase(candidate)
		index := strings.IndexByte(base, '-')
		if index <= 0 || !isModelFileName(base) || normalizedFileBase(base[index+1:]) != wantedBase {
			continue
		}
		fileID, err := strconv.ParseInt(base[:index], 10, 64)
		if err != nil || fileID <= bestID {
			continue
		}
		bestID = fileID
		best = choice
	}
	return best, bestID >= 0
}

func stripModelExtension(value string) string {
	lower := strings.ToLower(value)
	for _, extension := range modelFileExtensions {
		if strings.HasSuffix(lower, extension) {
			return value[:len(value)-len(extension)]
		}
	}
	return value
}

func modelReferenceKeys(value string) []string {
	normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "\\", "/"))
	normalized = strings.TrimPrefix(normalized, "./")
	normalized = strings.TrimPrefix(normalized, "/")
	if normalized == "" {
		return nil
	}
	keys := []string{normalized}
	base := normalized
	if index := strings.LastIndex(base, "/"); index >= 0 {
		base = base[index+1:]
		if base != "" && base != normalized {
			keys = append(keys, base)
		}
	}
	if without := stripModelExtension(base); without != "" && without != base {
		keys = append(keys, without)
	}
	if without := stripModelExtension(normalized); without != "" && without != normalized && without != base {
		keys = append(keys, without)
	}
	return keys
}

func isAllowedMissingModel(allowed map[string]bool, value any) bool {
	for _, key := range modelReferenceKeys(fmt.Sprint(value)) {
		if allowed[key] {
			return true
		}
	}
	return false
}

func promptLink(value any) (string, int, bool) {
	link, ok := value.([]any)
	if !ok || len(link) != 2 {
		return "", 0, false
	}
	id, ok := link[0].(string)
	index, numeric := link[1].(float64)
	if !ok || !numeric || index < 0 || math.Trunc(index) != index || index > 65535 {
		return "", 0, false
	}
	return id, int(index), true
}

func compatiblePorts(output, input string) bool {
	if output == "*" || input == "*" {
		return true
	}
	for _, out := range strings.Split(output, ",") {
		for _, in := range strings.Split(input, ",") {
			if strings.TrimSpace(out) == strings.TrimSpace(in) {
				return true
			}
		}
	}
	return input == "COMBO" && output == "STRING"
}

func validatePrompt(prompt map[string]dto.ComfyPromptNode, catalog map[string]dto.ComfyNodeDefinition, allowedMissing map[string]bool) []dto.ComfyDiagnostic {
	var diagnostics []dto.ComfyDiagnostic
	add := func(severity, id, input, message string) {
		diagnostics = append(diagnostics, dto.ComfyDiagnostic{Severity: severity, NodeID: id, WidgetName: input, Message: message})
	}
	if len(prompt) == 0 || len(prompt) > 512 {
		add("error", "", "", "Workflow must contain between 1 and 512 nodes")
		return diagnostics
	}
	for id, node := range prompt {
		if id == "" || len(id) > 128 {
			add("error", id, "", "Invalid node ID")
			continue
		}
		def, exists := catalog[node.ClassType]
		if !exists {
			add("error", id, "", "Node type is not installed: "+node.ClassType)
			continue
		}
		for name, value := range node.Inputs {
			spec, exists := inputSpec(def, name)
			if !exists {
				add("error", id, name, "Unknown input: "+name)
				continue
			}
			if fromID, slot, linked := promptLink(value); linked {
				from, exists := prompt[fromID]
				fromDef, known := catalog[from.ClassType]
				if !exists || !known || slot >= len(fromDef.Output) {
					add("error", id, name, "Source node or output slot does not exist")
				} else if !compatiblePorts(fromDef.Output[slot], inputType(spec)) {
					add("error", id, name, "Incompatible connection: "+fromDef.Output[slot]+" → "+inputType(spec))
				}
				continue
			}
			switch inputType(spec) {
			case "INT", "FLOAT":
				number, ok := value.(float64)
				if !ok || (inputType(spec) == "INT" && math.Trunc(number) != number) {
					add("error", id, name, "Expected a numeric value")
					continue
				}
				if len(spec) > 1 {
					var limits map[string]any
					_ = json.Unmarshal(spec[1], &limits)
					if min, ok := limits["min"].(float64); ok && number < min {
						add("error", id, name, "Value is below minimum")
					}
					if max, ok := limits["max"].(float64); ok && number > max {
						add("error", id, name, "Value is above maximum")
					}
				}
			case "STRING":
				if _, ok := value.(string); !ok {
					add("error", id, name, "Expected a string value")
				}
			case "BOOLEAN":
				if _, ok := value.(bool); !ok {
					add("error", id, name, "Expected a boolean value")
				}
			case "COMBO":
				choices := comboChoices(spec)
				if len(choices) == 0 {
					add("warning", id, name, "No options are available; configure this input in ComfyUI")
				} else {
					encoded, _ := json.Marshal(value)
					found := false
					for _, choice := range choices {
						candidate, _ := json.Marshal(choice)
						if string(candidate) == string(encoded) {
							found = true
							break
						}
					}
					if !found {
						if resolved, ok := installedChoice(choices, value); ok {
							node.Inputs[name] = resolved
							found = true
						}
					}
					if !found && isAllowedMissingModel(allowedMissing, value) {
						found = true
					}
					if !found {
						add("error", id, name, "Value is not available in the connected ComfyUI")
					}
				}
			}
		}
		for name := range def.Input["required"] {
			if _, exists := node.Inputs[name]; !exists {
				add("warning", id, name, "Required input needs configuration")
			}
		}
	}
	return diagnostics
}

func projectOperations(prompt map[string]dto.ComfyPromptNode, operations []dto.ComfyGraphOperation, catalog map[string]dto.ComfyNodeDefinition) (map[string]dto.ComfyPromptNode, error) {
	data, err := json.Marshal(prompt)
	if err != nil {
		return nil, err
	}
	projected := map[string]dto.ComfyPromptNode{}
	if len(data) > 0 && string(data) != "null" {
		if err := json.Unmarshal(data, &projected); err != nil {
			return nil, err
		}
	}
	if len(operations) == 0 || len(operations) > 256 {
		return nil, fmt.Errorf("Expected between 1 and 256 operations")
	}
	for _, op := range operations {
		if op.NodeID == "" || len(op.NodeID) > 128 {
			return nil, fmt.Errorf("Invalid operation node ID")
		}
		node, exists := projected[op.NodeID]
		switch op.Op {
		case "add_node":
			if exists {
				return nil, fmt.Errorf("Node %s already exists", op.NodeID)
			}
			if _, known := catalog[op.ClassType]; !known {
				return nil, fmt.Errorf("Node type is not installed: %s", op.ClassType)
			}
			projected[op.NodeID] = dto.ComfyPromptNode{ClassType: op.ClassType, Inputs: map[string]any{}}
		case "remove_node":
			if !exists {
				return nil, fmt.Errorf("Node %s does not exist", op.NodeID)
			}
			delete(projected, op.NodeID)
			for _, other := range projected {
				for name, value := range other.Inputs {
					if id, _, linked := promptLink(value); linked && id == op.NodeID {
						delete(other.Inputs, name)
					}
				}
			}
		case "set_widget", "connect", "disconnect":
			if !exists {
				return nil, fmt.Errorf("Node %s does not exist", op.NodeID)
			}
			name := op.Input
			if op.Op == "set_widget" {
				name = op.WidgetName
			}
			if _, known := inputSpec(catalog[node.ClassType], name); !known {
				return nil, fmt.Errorf("Unknown input %s on node %s", name, op.NodeID)
			}
			if node.Inputs == nil {
				node.Inputs = map[string]any{}
			}
			if op.Op == "disconnect" {
				delete(node.Inputs, name)
			} else if op.Op == "connect" {
				if op.Output < 0 {
					return nil, fmt.Errorf("Invalid output slot")
				}
				node.Inputs[name] = []any{op.FromID, float64(op.Output)}
			} else {
				if _, _, linked := promptLink(node.Inputs[name]); linked {
					return nil, fmt.Errorf("Input %s on node %s is connected; disconnect it before changing the widget", name, op.NodeID)
				}
				if _, _, linked := promptLink(op.Value); linked {
					return nil, fmt.Errorf("Use connect to modify a connection")
				}
				node.Inputs[name] = op.Value
			}
			projected[op.NodeID] = node
		default:
			return nil, fmt.Errorf("Unknown graph operation: %s", op.Op)
		}
	}
	return projected, nil
}

func canonicalizeOperations(request dto.ComfyGPTRequest, proposal *dto.ComfyGPTProposal) {
	added := map[string]string{}
	for _, op := range proposal.Operations {
		if op.Op == "add_node" {
			added[op.NodeID] = op.ClassType
		}
	}
	for index := range proposal.Operations {
		op := &proposal.Operations[index]
		if op.Op != "set_widget" || op.WidgetName == "" {
			continue
		}
		classType := op.ClassType
		if classType == "" {
			classType = added[op.NodeID]
		}
		if classType == "" {
			if node, ok := request.Prompt[op.NodeID]; ok {
				classType = node.ClassType
			}
		}
		definition, ok := request.Catalog[classType]
		if !ok {
			continue
		}
		spec, ok := inputSpec(definition, op.WidgetName)
		if !ok || inputType(spec) != "COMBO" {
			continue
		}
		if resolved, ok := installedChoice(comboChoices(spec), op.Value); ok {
			op.Value = resolved
		}
	}
}

func validateProposal(request dto.ComfyGPTRequest, proposal *dto.ComfyGPTProposal) error {
	proposal.Action, proposal.BaseRevision = request.Action, request.Revision
	var prompt map[string]dto.ComfyPromptNode
	if request.Action == "explain" {
		proposal.Workflow, proposal.Operations = nil, nil
		return nil
	}
	if request.Action == "generate" {
		if len(proposal.Operations) > 0 {
			return fmt.Errorf("Generation must return a workflow")
		}
		prompt = proposal.Workflow
	} else {
		if len(proposal.Workflow) > 0 {
			return fmt.Errorf("Edits must return operations, not replace the workflow")
		}
		if len(proposal.Operations) == 0 && request.Action == "diagnose" {
			return nil
		}
		canonicalizeOperations(request, proposal)
		var err error
		prompt, err = projectOperations(request.Prompt, proposal.Operations, request.Catalog)
		if err != nil {
			return err
		}
	}
	allowedMissing := map[string]bool{}
	for _, missing := range proposal.MissingModels {
		for _, value := range []string{missing.FileName, missing.Name} {
			for _, key := range modelReferenceKeys(value) {
				allowedMissing[key] = true
			}
		}
	}
	proposal.Diagnostics = append(proposal.Diagnostics, validatePrompt(prompt, request.Catalog, allowedMissing)...)
	var problems []string
	for _, diagnostic := range proposal.Diagnostics {
		if diagnostic.Severity == "error" {
			problems = append(problems, diagnostic.NodeID+"/"+diagnostic.WidgetName+": "+diagnostic.Message)
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, "; "))
	}
	return nil
}
