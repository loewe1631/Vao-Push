package main

import (
	_ "embed"
	"encoding/json"
	"strings"
	"unicode"
)

//go:embed card_viewports.json
var viewportData []byte

type cardViewport struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	Reference bool `json:"incident_reference"`
}

var cardViewports = func() map[string]cardViewport {
	var values map[string]cardViewport
	if err := json.Unmarshal(viewportData, &values); err != nil {
		panic(err)
	}
	return values
}()

func cardLayoutRisks(design CardDesign, raw []byte) []publicationWarning {
	var state State
	_ = json.Unmarshal(raw, &state)
	var risks []publicationWarning
	for client := range []int{1, 2, 3} {
		schema := client + 1
		projected := projectCard(design, schema)
		for _, family := range []string{"small", "medium", "large", "extraLarge"} {
			viewport := cardViewports[family]
			seen := map[string]bool{}
			add := func(n LayoutNode, code, severity, zh, en string) {
				key := n.ID + ":" + code
				if seen[key] {
					return
				}
				seen[key] = true
				risks = append(risks, publicationWarning{
					Code: code, Family: family, Node: n.ID, Message: zh, English: en,
					Severity: severity, Representation: schema,
				})
			}
			var measure func(LayoutNode, map[string]Field, int, bool) (int, int)
			measure = func(n LayoutNode, fields map[string]Field, width int, fixedContainer bool) (int, int) {
				if n.VisibleWhen != "" && !fieldPresent(fields[strings.TrimPrefix(n.VisibleWhen, "fields.")]) {
					return 0, 0
				}
				bound := strings.HasPrefix(n.Bind, "fields.")
				field := fields[strings.TrimPrefix(n.Bind, "fields.")]
				if n.HideIfEmpty && n.Text == "" && bound && !fieldPresent(field) {
					return 0, 0
				}
				padding := n.Padding * 2
				fixed := n.Flex != nil && *n.Flex == 0
				isContainer := n.Type == "row" || n.Type == "column" || n.Type == "grid" || n.Type == "list"
				if isContainer && fixed {
					fixedContainer = true
				}
				width = max(0, width-padding)
				var minWidth, minHeight int
				switch n.Type {
				case "row", "column", "grid":
					gap := 8
					if n.Type == "column" {
						gap = 5
					}
					if n.Spacing != nil {
						gap = *n.Spacing
					}
					active := 0
					for _, child := range n.Children {
						w, h := measure(child, fields, width, fixedContainer)
						if w == 0 && h == 0 {
							continue
						}
						if n.Type == "row" {
							minWidth += w
							minHeight = max(minHeight, h)
						} else if n.Type == "column" {
							minWidth = max(minWidth, w)
							minHeight += h
						} else {
							minWidth = max(minWidth, w)
							minHeight = max(minHeight, h)
						}
						active++
					}
					if n.Type == "row" {
						minWidth += max(0, active-1) * gap
					} else if n.Type == "column" {
						minHeight += max(0, active-1) * gap
					}
				case "list":
					if n.Row != nil && state.Items != nil {
						used := 0
						for _, item := range *state.Items {
							w, h := measure(*n.Row, item.Fields, width, fixedContainer)
							if w+h == 0 {
								continue
							}
							used++
							minWidth = max(minWidth, w)
							// Row count depends on the client and widget family.
							minHeight = max(minHeight, h)
							if used >= min(n.Limit, rowLimitForFamily(family)) {
								break
							}
						}
					}
				case "icon":
					minWidth = n.IconSize
					if minWidth == 0 {
						minWidth = 20
					}
					minHeight = minWidth
				case "text", "number", "badge":
					size := n.FontSize
					if size == 0 {
						size = 16
						if n.Type == "text" {
							size = 13
						}
					}
					text := n.Text
					if text == "" {
						_ = json.Unmarshal(field.Value, &text)
					}
					if fixedContainer && n.Type == "text" && (field.Type == "text" || n.Text != "") {
						// Conservative glyph floor for the observed Han text incident.
						// Other scripts, fonts and future data remain advisory.
						han := 0
						for _, line := range strings.Split(text, "\n") {
							count := 0
							for _, char := range line {
								if unicode.Is(unicode.Han, char) {
									count++
								}
							}
							han = max(han, count)
						}
						if viewport.Reference && han*size*4/5 > width {
							add(n, "fixed_text_overflow", "error",
								"长文字位于 flex: 0 容器，超出参考宽度。请改用弹性容器，让文字可换行。",
								"Long text is inside a flex: 0 container and exceeds the reference width. Use a flexible container so it can wrap.")
						} else if bound || len([]rune(text)) > 24 {
							add(n, "fixed_text_risk", "warning",
								"固定宽度容器内的文字可能裁切，请用最长样本在对应设备检查。",
								"Text in a fixed-width container can clip. Check this family on device with your longest sample.")
						}
					}
				case "divider":
					minHeight = 1
				case "spacer":
					// Spacers can yield to readable content.
				}
				minWidth += padding
				minHeight += padding
				if minWidth > width+padding || minHeight+24 > viewport.Height {
					severity := "warning"
					if viewport.Reference {
						severity = "error"
					}
					add(n, "minimum_layout_overflow", severity,
						"组件尺寸、间距或边距超过参考画布，请缩小组件或拆分布局。",
						"Component sizes, spacing or padding exceed the reference canvas. Reduce them or reorganize the layout.")
				}
				return minWidth, minHeight
			}
			measure(effectiveLayout(projected, family), fieldMap(state), viewport.Width, false)
		}
	}
	return risks
}

func fieldMap(state State) map[string]Field {
	if state.Fields == nil {
		return nil
	}
	return *state.Fields
}

func fieldPresent(field Field) bool {
	value := strings.TrimSpace(string(field.Value))
	if value == "" || value == "null" {
		return false
	}
	var text string
	if json.Unmarshal(field.Value, &text) == nil {
		return strings.TrimSpace(text) != ""
	}
	return true
}

func rowLimitForFamily(family string) int {
	switch family {
	case "small":
		return 1
	case "medium":
		return 3
	default:
		return 12
	}
}
