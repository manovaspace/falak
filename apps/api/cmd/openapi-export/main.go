package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

func main() {
	input := flag.String("input", "openapi/openapi.yaml", "OpenAPI YAML input")
	output := flag.String("output", "openapi/openapi.json", "canonical JSON output")
	flag.Parse()
	if err := export(*input, *output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func export(input, output string) error {
	source, err := os.Open(input)
	if err != nil {
		return fmt.Errorf("open OpenAPI YAML: %w", err)
	}
	defer func() { _ = source.Close() }()

	var document yaml.Node
	if err := yaml.NewDecoder(source).Decode(&document); err != nil {
		return fmt.Errorf("parse OpenAPI YAML: %w", err)
	}
	value, err := nodeValue(&document)
	if err != nil {
		return fmt.Errorf("convert OpenAPI YAML: %w", err)
	}
	file, err := os.Create(output)
	if err != nil {
		return fmt.Errorf("create OpenAPI JSON: %w", err)
	}
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		_ = file.Close()
		return fmt.Errorf("write OpenAPI JSON: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close OpenAPI JSON: %w", err)
	}
	return nil
}

func nodeValue(node *yaml.Node) (any, error) {
	if node.Kind == yaml.DocumentNode {
		if len(node.Content) != 1 {
			return nil, fmt.Errorf("expected one YAML document")
		}
		return nodeValue(node.Content[0])
	}
	switch node.Kind {
	case yaml.MappingNode:
		result := make(map[string]any, len(node.Content)/2)
		for index := 0; index < len(node.Content); index += 2 {
			key := node.Content[index]
			if key.Kind != yaml.ScalarNode || key.Tag != "!!str" {
				return nil, fmt.Errorf("OpenAPI mapping keys must be strings")
			}
			value, err := nodeValue(node.Content[index+1])
			if err != nil {
				return nil, err
			}
			result[key.Value] = value
		}
		return result, nil
	case yaml.SequenceNode:
		result := make([]any, len(node.Content))
		for index, child := range node.Content {
			value, err := nodeValue(child)
			if err != nil {
				return nil, err
			}
			result[index] = value
		}
		return result, nil
	case yaml.ScalarNode:
		var value any
		if err := node.Decode(&value); err != nil {
			return nil, err
		}
		return value, nil
	case yaml.AliasNode:
		return nodeValue(node.Alias)
	default:
		return nil, fmt.Errorf("unsupported YAML node kind %d", node.Kind)
	}
}
