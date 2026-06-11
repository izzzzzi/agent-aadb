package ui

import (
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Element struct {
	Ref           string `json:"ref"`
	Type          string `json:"type"`
	Text          string `json:"text,omitempty"`
	ContentDesc   string `json:"content_desc,omitempty"`
	ResourceID    string `json:"resource_id,omitempty"`
	ClassName     string `json:"class_name,omitempty"`
	Package       string `json:"package,omitempty"`
	Bounds        []int  `json:"bounds"` // [x1, y1, x2, y2]
	Clickable     bool   `json:"clickable"`
	Focusable     bool   `json:"focusable"`
	Checkable     bool   `json:"checkable"`
	Checked       bool   `json:"checked,omitempty"`
	Scrollable    bool   `json:"scrollable,omitempty"`
	Enabled       bool   `json:"enabled"`
	LongClickable bool   `json:"long_clickable,omitempty"`
	VisibleToUser bool   `json:"visible_to_user,omitempty"`
	Index         int    `json:"index"`
}

type Snapshot struct {
	Elements    []Element           `json:"elements"`
	Inputs      []Element           `json:"inputs"`
	Context     map[string]string   `json:"context,omitempty"`
	ElementRefs map[string]int      `json:"-"` // ref -> element index
}

type rawNode struct {
	XMLName      xml.Name `xml:"node"`
	Index        string   `xml:"index,attr"`
	Text         string   `xml:"text,attr"`
	ResourceID   string   `xml:"resource-id,attr"`
	ClassName    string   `xml:"class,attr"`
	Package      string   `xml:"package,attr"`
	ContentDesc  string   `xml:"content-desc,attr"`
	Checkable    string   `xml:"checkable,attr"`
	Checked      string   `xml:"checked,attr"`
	Clickable    string   `xml:"clickable,attr"`
	Enabled      string   `xml:"enabled,attr"`
	Focusable    string   `xml:"focusable,attr"`
	Focused      string   `xml:"focused,attr"`
	Scrollable   string   `xml:"scrollable,attr"`
	LongClickable string  `xml:"long-clickable,attr"`
	Password     string   `xml:"password,attr"`
	Selected     string   `xml:"selected,attr"`
	VisibleToUser string  `xml:"visible-to-user,attr"`
	Bounds       string   `xml:"bounds,attr"`
	Nodes        []rawNode `xml:"node"`
}

// ParseUIXML parses the Android UI hierarchy XML and returns actionable elements.
func ParseUIXML(xmlContent string) (*Snapshot, error) {
	// The XML from uiautomator is usually wrapped in <hierarchy><node>...</node></hierarchy>
	// Try to find the root <node> element
	startIdx := strings.Index(xmlContent, "<node")
	if startIdx == -1 {
		return nil, fmt.Errorf("no <node> element found in UI XML")
	}
	xmlContent = xmlContent[startIdx:]

	// Find matching closing tag
	endIdx := strings.LastIndex(xmlContent, "</node>")
	if endIdx == -1 {
		return nil, fmt.Errorf("no closing </node> found in UI XML")
	}
	xmlContent = xmlContent[:endIdx+len("</node>")]

	var root rawNode
	if err := xml.Unmarshal([]byte(xmlContent), &root); err != nil {
		return nil, fmt.Errorf("xml parse error: %w", err)
	}

	snapshot := &Snapshot{
		ElementRefs: make(map[string]int),
		Context:     make(map[string]string),
	}

	// Extract context from attributes
	extractContext(root, snapshot.Context)

	// Flatten all nodes
	var allNodes []rawNode
	flattenNodes(root, &allNodes)

	elementIdx := 0
	inputIdx := 0

	for _, n := range allNodes {
		elem := nodeToElement(n)
		if elem == nil {
			continue
		}

		elem.Index = elementIdx

		// Categorize as input or element
		isInput := isInputType(elem.ClassName)

		if isInput {
			ref := fmt.Sprintf("@i%d", inputIdx+1)
			elem.Ref = ref
			snapshot.Inputs = append(snapshot.Inputs, *elem)
			snapshot.ElementRefs[ref] = elementIdx
			inputIdx++
		} else if elem.Clickable || elem.LongClickable || isActionable(elem.ClassName) {
			ref := fmt.Sprintf("@e%d", elementIdx+1)
			elem.Ref = ref
			snapshot.Elements = append(snapshot.Elements, *elem)
			snapshot.ElementRefs[ref] = elementIdx
			elementIdx++
		} else if elem.Text != "" || elem.ContentDesc != "" {
			// Text-only elements
			ref := fmt.Sprintf("@t%d", elementIdx+1)
			elem.Ref = ref
			snapshot.Elements = append(snapshot.Elements, *elem)
			snapshot.ElementRefs[ref] = elementIdx
			elementIdx++
		}
	}

	return snapshot, nil
}

func extractContext(n rawNode, ctx map[string]string) {
	if n.Package != "" {
		ctx["package"] = n.Package
	}
}

func flattenNodes(n rawNode, out *[]rawNode) {
	*out = append(*out, n)
	for _, child := range n.Nodes {
		flattenNodes(child, out)
	}
}

func nodeToElement(n rawNode) *Element {
	bounds := parseBounds(n.Bounds)
	if bounds == nil {
		return nil
	}

	return &Element{
		Type:          guessType(n.ClassName),
		Text:          n.Text,
		ContentDesc:   n.ContentDesc,
		ResourceID:    n.ResourceID,
		ClassName:     n.ClassName,
		Package:       n.Package,
		Bounds:        bounds,
		Clickable:     n.Clickable == "true",
		Focusable:     n.Focusable == "true",
		Checkable:     n.Checkable == "true",
		Checked:       n.Checked == "true",
		Scrollable:    n.Scrollable == "true",
		Enabled:       n.Enabled != "false",
		LongClickable: n.LongClickable == "true",
		VisibleToUser: n.VisibleToUser != "false",
	}
}

func parseBounds(boundsStr string) []int {
	re := regexp.MustCompile(`\[(\d+),(\d+)\]\[(\d+),(\d+)\]`)
	matches := re.FindStringSubmatch(boundsStr)
	if len(matches) < 5 {
		return nil
	}
	x1, _ := strconv.Atoi(matches[1])
	y1, _ := strconv.Atoi(matches[2])
	x2, _ := strconv.Atoi(matches[3])
	y2, _ := strconv.Atoi(matches[4])
	return []int{x1, y1, x2, y2}
}

func center(bounds []int) (int, int) {
	if len(bounds) < 4 {
		return 0, 0
	}
	return (bounds[0] + bounds[2]) / 2, (bounds[1] + bounds[3]) / 2
}

// Center returns the center point of an element.
func (e *Element) Center() (int, int) {
	return center(e.Bounds)
}

func guessType(className string) string {
	className = strings.ToLower(className)
	switch {
	case strings.Contains(className, "button"):
		return "button"
	case strings.Contains(className, "edittext"), strings.Contains(className, "edit_text"):
		return "edittext"
	case strings.Contains(className, "image"):
		return "image"
	case strings.Contains(className, "text"):
		return "text"
	case strings.Contains(className, "checkbox"):
		return "checkbox"
	case strings.Contains(className, "radio"):
		return "radio"
	case strings.Contains(className, "switch"):
		return "switch"
	case strings.Contains(className, "spinner"):
		return "dropdown"
	case strings.Contains(className, "list"):
		return "list"
	case strings.Contains(className, "web"):
		return "webview"
	default:
		return "view"
	}
}

func isInputType(className string) bool {
	className = strings.ToLower(className)
	return strings.Contains(className, "edittext") ||
		strings.Contains(className, "edit_text") ||
		strings.Contains(className, "search")
}

func isActionable(className string) bool {
	className = strings.ToLower(className)
	return strings.Contains(className, "checkbox") ||
		strings.Contains(className, "radiobutton") ||
		strings.Contains(className, "switch") ||
		strings.Contains(className, "spinner") ||
		strings.Contains(className, "seekbar")
}

// FindElementByText finds an element matching the given text (case-insensitive contains).
func (s *Snapshot) FindElementByText(text string) *Element {
	lower := strings.ToLower(text)
	for i := range s.Elements {
		if strings.Contains(strings.ToLower(s.Elements[i].Text), lower) ||
			strings.Contains(strings.ToLower(s.Elements[i].ContentDesc), lower) {
			return &s.Elements[i]
		}
	}
	for i := range s.Inputs {
		if strings.Contains(strings.ToLower(s.Inputs[i].Text), lower) ||
			strings.Contains(strings.ToLower(s.Inputs[i].ContentDesc), lower) {
			return &s.Inputs[i]
		}
	}
	return nil
}

// FindElementByRef finds an element by its ref string.
func (s *Snapshot) FindElementByRef(ref string) *Element {
	for i := range s.Elements {
		if s.Elements[i].Ref == ref {
			return &s.Elements[i]
		}
	}
	for i := range s.Inputs {
		if s.Inputs[i].Ref == ref {
			return &s.Inputs[i]
		}
	}
	return nil
}

// FindElementByResourceID finds an element by resource-id (exact match).
func (s *Snapshot) FindElementByResourceID(id string) *Element {
	for i := range s.Elements {
		if s.Elements[i].ResourceID == id {
			return &s.Elements[i]
		}
	}
	for i := range s.Inputs {
		if s.Inputs[i].ResourceID == id {
			return &s.Inputs[i]
		}
	}
	return nil
}
