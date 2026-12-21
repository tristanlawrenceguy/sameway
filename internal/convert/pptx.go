package convert

import (
	"encoding/xml"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// pptPara is one paragraph of a slide: its runs of text, joined.
type pptPara struct {
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (p pptPara) text() string {
	var t strings.Builder
	for _, r := range p.Runs {
		t.WriteString(r.Text)
	}
	return t.String()
}

// pptSlide is what is read of one slide: its shapes, each a title or
// not, with their paragraphs, and its tables.
type pptSlide struct {
	Shapes []struct {
		Placeholder *struct {
			Type string `xml:"type,attr"`
		} `xml:"nvSpPr>nvPr>ph"`
		Paragraphs []pptPara `xml:"txBody>p"`
	} `xml:"cSld>spTree>sp"`
	Tables []struct {
		Rows []struct {
			Cells []struct {
				Paragraphs []pptPara `xml:"txBody>p"`
			} `xml:"tc"`
		} `xml:"graphic>graphicData>tbl>tr"`
	} `xml:"cSld>spTree>graphicFrame"`
}

// pptx reads each slide: its title as a heading, its text as paragraphs
// or list items.
func pptx(data []byte) (string, error) {
	parts, err := unzip(data)
	if err != nil {
		return "", err
	}
	var names []string
	for name := range parts {
		if strings.HasPrefix(name, "ppt/slides/slide") && strings.HasSuffix(name, ".xml") {
			names = append(names, name)
		}
	}
	sort.Slice(names, func(i, j int) bool { return slideNumber(names[i]) < slideNumber(names[j]) })
	if len(names) == 0 {
		return "", fmt.Errorf("not a presentation: no slides")
	}
	var b strings.Builder
	for i, name := range names {
		var slide pptSlide
		if err := xml.Unmarshal(parts[name], &slide); err != nil {
			continue
		}
		b.WriteString(strings.Join(slide.lines(i+1), "\n") + "\n\n")
	}
	return b.String(), nil
}

// lines is the slide as Markdown lines: its title as a heading (Slide n
// when it has none), the rest of its text as list items, then its tables.
func (s pptSlide) lines(n int) []string {
	titled := false
	var lines []string
	for _, sh := range s.Shapes {
		isTitle := sh.Placeholder != nil && (sh.Placeholder.Type == "title" || sh.Placeholder.Type == "ctrTitle")
		for _, p := range sh.Paragraphs {
			text := strings.TrimSpace(p.text())
			if text == "" {
				continue
			}
			if isTitle && !titled {
				lines = append(lines, "## "+text+"\n")
				titled = true
			} else {
				lines = append(lines, "- "+text)
			}
		}
	}
	for _, tbl := range s.Tables {
		var rows [][]string
		for _, r := range tbl.Rows {
			var cells []string
			for _, c := range r.Cells {
				var t strings.Builder
				for _, p := range c.Paragraphs {
					t.WriteString(p.text())
					t.WriteString(" ")
				}
				cells = append(cells, strings.TrimSpace(t.String()))
			}
			rows = append(rows, cells)
		}
		if len(rows) > 0 {
			lines = append(lines, "\n"+table(rows))
		}
	}
	if !titled {
		lines = append([]string{fmt.Sprintf("## Slide %d\n", n)}, lines...)
	}
	return lines
}

func slideNumber(name string) int {
	n, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(name, "ppt/slides/slide"), ".xml"))
	return n
}
