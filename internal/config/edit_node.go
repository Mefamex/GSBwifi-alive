package config

import (
	"bytes"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// updateYAMLNode updates one editable key inside an existing YAML document
// while preserving comments, blank-line hints, and key ordering.
func updateYAMLNode(data []byte, key, normalized string, fc fileConfig) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("config.yaml ayrıştırılamadı: %w", err)
	}
	if doc.Kind == 0 || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return yaml.Marshal(&fc)
	}

	root := doc.Content[0]
	targetMap := root
	leafKey := key
	if section, sub, ok := strings.Cut(key, "."); ok {
		val := findOrAddMappingValue(root, section)
		if val.Kind != yaml.MappingNode {
			val.Kind = yaml.MappingNode
			val.Tag = "!!map"
			val.Value = ""
			val.Content = nil
		}
		targetMap = val
		leafKey = sub
	}

	valNode := findOrAddScalarValue(targetMap, leafKey)
	setNodeValue(valNode, key, normalized)

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, fmt.Errorf("config.yaml oluşturulamadı: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("config.yaml oluşturulamadı: %w", err)
	}
	return buf.Bytes(), nil
}

func findMappingPair(m *yaml.Node, key string) (*yaml.Node, *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i], m.Content[i+1]
		}
	}
	return nil, nil
}

func findOrAddMappingValue(m *yaml.Node, key string) *yaml.Node {
	if _, val := findMappingPair(m, key); val != nil {
		return val
	}
	k := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
	v := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	m.Content = append(m.Content, k, v)
	return v
}

func findOrAddScalarValue(m *yaml.Node, key string) *yaml.Node {
	if _, val := findMappingPair(m, key); val != nil {
		return val
	}
	k := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}
	v := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str"}
	m.Content = append(m.Content, k, v)
	return v
}

func setNodeValue(val *yaml.Node, fullKey, normalized string) {
	switch fullKey {
	case "check_interval":
		val.Kind = yaml.ScalarNode
		val.Tag = "!!int"
		val.Style = 0
		val.Value = normalized
		val.Content = nil
	case "update_check", "auto_update":
		val.Kind = yaml.ScalarNode
		val.Tag = "!!bool"
		val.Style = 0
		val.Value = normalized
		val.Content = nil
	case "portal.test_urls":
		val.Kind = yaml.SequenceNode
		val.Tag = "!!seq"
		val.Value = ""
		val.Content = nil
		if normalized == "" {
			val.Style = yaml.FlowStyle
			return
		}
		val.Style = 0
		for _, item := range parseCommaList(normalized) {
			val.Content = append(val.Content, &yaml.Node{
				Kind:  yaml.ScalarNode,
				Tag:   "!!str",
				Value: item,
			})
		}
	default:
		val.Kind = yaml.ScalarNode
		val.Tag = "!!str"
		val.Style = 0
		val.Value = normalized
		val.Content = nil
	}
}
