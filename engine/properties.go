package engine

import (
	"strings"

	d "github.com/imuxin/mygo-quietui/document"
	"golang.org/x/net/html"
	"gopkg.in/yaml.v3"
)

func frontMatter(source string) ([]d.Property, string) {
	body, ok := strings.CutPrefix(source, "---\n")
	if !ok {
		return nil, source
	}
	raw, rest, found := strings.Cut(body, "\n---\n")
	if !found {
		if !strings.HasSuffix(body, "\n---") {
			return nil, source
		}
		raw, rest = strings.TrimSuffix(body, "\n---"), ""
	}
	var doc yaml.Node
	if yaml.Unmarshal([]byte(raw), &doc) != nil || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, source
	}
	entries := doc.Content[0].Content
	var props []d.Property
	for i := 0; i+1 < len(entries); i += 2 {
		k, v := entries[i], entries[i+1]
		value := v.Value
		if v.Kind == yaml.SequenceNode {
			var items []string
			for _, n := range v.Content {
				items = append(items, n.Value)
			}
			value = strings.Join(items, "、")
		} else if v.Kind == yaml.MappingNode {
			b, _ := yaml.Marshal(v)
			value = strings.TrimSpace(string(b))
		}
		props = append(props, d.Property{Name: k.Value, Kind: v.ShortTag(), Value: value})
	}
	return props, rest
}
func (m *markup) properties(n *html.Node) {
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		if child.Data != "property" {
			continue
		}
		prop := d.Property{Name: attr(child, "name"), Kind: attr(child, "type"), Value: textOf(child)}
		if prop.Kind == "list" {
			var values []string
			for item := child.FirstChild; item != nil; item = item.NextSibling {
				if item.Data == "item" {
					values = append(values, textOf(item))
				}
			}
			prop.Value = strings.Join(values, "、")
		}
		m.page.Properties = append(m.page.Properties, prop)
	}
}
func (m *markup) comments(n *html.Node) {
	for node := n.FirstChild; node != nil; node = node.NextSibling {
		if node.Data != "comment" {
			continue
		}
		thread := d.Comment{ID: attr(node, "id"), Quote: attr(node, "quote"), Resolved: attr(node, "solved-at") != ""}
		for r := node.FirstChild; r != nil; r = r.NextSibling {
			if r.Data == "reply" {
				thread.Replies = append(thread.Replies, d.Reply{ID: attr(r, "id"), Edited: attr(r, "edited") != "", Author: attr(r, "author"), At: attr(r, "at"), Text: inlineNode(r, d.Marks{})})
			}
		}
		for r := node.FirstChild; r != nil; r = r.NextSibling {
			if r.Data != "reaction" {
				continue
			}
			for i, reply := range thread.Replies {
				if emoji := attr(r, "emoji"); reply.ID == attr(r, "reply") && emoji != "" {
					thread.Replies[i].Reactions = append(reply.Reactions, emoji)
					break
				}
			}
		}
		m.page.Comments = append(m.page.Comments, thread)
	}
}
