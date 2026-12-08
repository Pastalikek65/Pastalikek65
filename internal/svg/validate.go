package svg

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

var forbiddenElements = map[string]bool{
	"script":           true,
	"foreignobject":    true,
	"iframe":           true,
	"object":           true,
	"embed":            true,
	"audio":            true,
	"video":            true,
	"filter":           true,
	"fegaussianblur":   true,
	"feimage":          true,
	"image":            true,
	"animate":          true,
	"animatetransform": true,
	"set":              true,
}

var nonNegativeNumericAttrs = map[string]bool{
	"width":  true,
	"height": true,
	"r":      true,
	"rx":     true,
	"ry":     true,
}

var numericGeometryAttrs = map[string]bool{
	"x":      true,
	"y":      true,
	"x1":     true,
	"y1":     true,
	"x2":     true,
	"y2":     true,
	"cx":     true,
	"cy":     true,
	"r":      true,
	"rx":     true,
	"ry":     true,
	"width":  true,
	"height": true,
}

// Validate enforces strict XML well-formedness, accessibility metadata, geometry
// sanity, and GitHub SVG sanitizer rules on a rendered SVG payload.
func Validate(data []byte) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return errors.New("svg: empty document")
	}

	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true

	var (
		rootSeen     bool
		hasTitle     bool
		hasDesc      bool
		titleText    strings.Builder
		descText     strings.Builder
		styleText    strings.Builder
		inTitle      bool
		inDesc       bool
		inStyle      bool
		elementStack []string
	)

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("svg xml parse error: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			local := strings.ToLower(t.Name.Local)
			if forbiddenElements[local] {
				return fmt.Errorf("svg sanitizer violation: forbidden element <%s>", t.Name.Local)
			}

			if !rootSeen {
				if local != "svg" {
					return fmt.Errorf("svg: root element is <%s>, want <svg>", t.Name.Local)
				}
				rootSeen = true
				if err := validateRootAttrs(t.Attr); err != nil {
					return err
				}
			}

			if err := validateElementAttrs(t.Name.Local, t.Attr); err != nil {
				return err
			}

			elementStack = append(elementStack, local)
			switch local {
			case "title":
				hasTitle = true
				inTitle = true
			case "desc":
				hasDesc = true
				inDesc = true
			case "style":
				inStyle = true
			}

		case xml.CharData:
			if inTitle {
				titleText.Write(t)
			}
			if inDesc {
				descText.Write(t)
			}
			if inStyle {
				styleText.Write(t)
			}

		case xml.EndElement:
			local := strings.ToLower(t.Name.Local)
			if len(elementStack) > 0 {
				elementStack = elementStack[:len(elementStack)-1]
			}
			switch local {
			case "title":
				inTitle = false
			case "desc":
				inDesc = false
			case "style":
				inStyle = false
			}
		}
	}

	if !rootSeen {
		return errors.New("svg: missing <svg> root element")
	}
	if !hasTitle || strings.TrimSpace(titleText.String()) == "" {
		return errors.New("svg accessibility violation: missing non-empty <title>")
	}
	if !hasDesc || strings.TrimSpace(descText.String()) == "" {
		return errors.New("svg accessibility violation: missing non-empty <desc>")
	}

	if err := validateStyleCSS(styleText.String()); err != nil {
		return err
	}

	return nil
}

func validateRootAttrs(attrs []xml.Attr) error {
	var hasXMLNS, hasWidth, hasHeight, hasViewBox, hasRole, hasAria bool
	for _, a := range attrs {
		name := strings.ToLower(a.Name.Local)
		val := strings.TrimSpace(a.Value)
		switch {
		case name == "xmlns" && a.Name.Space == "":
			if val != "http://www.w3.org/2000/svg" {
				return fmt.Errorf("svg: invalid xmlns %q", val)
			}
			hasXMLNS = true
		case name == "width":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil || v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("svg: invalid root width %q", val)
			}
			hasWidth = true
		case name == "height":
			v, err := strconv.ParseFloat(val, 64)
			if err != nil || v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("svg: invalid root height %q", val)
			}
			hasHeight = true
		case name == "viewbox":
			parts := strings.Fields(val)
			if len(parts) != 4 {
				return fmt.Errorf("svg: invalid viewBox %q", val)
			}
			for _, p := range parts {
				v, err := strconv.ParseFloat(p, 64)
				if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
					return fmt.Errorf("svg: invalid viewBox number %q", p)
				}
			}
			hasViewBox = true
		case name == "role":
			if val == "img" {
				hasRole = true
			}
		case name == "aria-labelledby":
			if val != "" {
				hasAria = true
			}
		}
	}
	if !hasXMLNS {
		return errors.New("svg: root missing xmlns=\"http://www.w3.org/2000/svg\"")
	}
	if !hasWidth || !hasHeight || !hasViewBox {
		return errors.New("svg: root missing explicit width, height, or viewBox")
	}
	if !hasRole || !hasAria {
		return errors.New("svg accessibility violation: root missing role=\"img\" or aria-labelledby")
	}
	return nil
}

func validateElementAttrs(elem string, attrs []xml.Attr) error {
	for _, a := range attrs {
		name := strings.ToLower(a.Name.Local)
		val := strings.TrimSpace(a.Value)
		lowerVal := strings.ToLower(val)

		// Reject inline event handlers (onload, onclick, onerror, etc.).
		if strings.HasPrefix(name, "on") {
			return fmt.Errorf("svg sanitizer violation: forbidden event attribute %q on <%s>", a.Name.Local, elem)
		}

		// Reject external URLs, javascript:, data:, or external url(...) refs.
		if !(name == "xmlns" && val == "http://www.w3.org/2000/svg") {
			if strings.Contains(lowerVal, "http://") ||
				strings.Contains(lowerVal, "https://") ||
				strings.Contains(lowerVal, "javascript:") ||
				strings.Contains(lowerVal, "data:") {
				return fmt.Errorf("svg sanitizer violation: external or script URI in %s=%q on <%s>", a.Name.Local, val, elem)
			}
		}

		// Guard geometry values against NaN, Inf, or negative dimensions.
		if strings.Contains(lowerVal, "nan") || strings.Contains(lowerVal, "inf") {
			if numericGeometryAttrs[name] || name == "points" || name == "d" || name == "viewbox" {
				return fmt.Errorf("svg geometry violation: invalid value %s=%q on <%s>", a.Name.Local, val, elem)
			}
		}
		if numericGeometryAttrs[name] {
			v, err := strconv.ParseFloat(val, 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return fmt.Errorf("svg geometry violation: non-numeric %s=%q on <%s>", a.Name.Local, val, elem)
			}
			if nonNegativeNumericAttrs[name] && v < 0 {
				return fmt.Errorf("svg geometry violation: negative %s=%q on <%s>", a.Name.Local, val, elem)
			}
		}
	}
	return nil
}

func validateStyleCSS(css string) error {
	lower := strings.ToLower(css)
	forbidden := []string{"@import", "http://", "https://", "javascript:", "expression(", "url("}
	for _, tok := range forbidden {
		if strings.Contains(lower, tok) {
			return fmt.Errorf("svg style sanitizer violation: forbidden token %q in <style>", tok)
		}
	}
	if strings.Contains(lower, "@keyframes") {
		if !strings.Contains(lower, "prefers-reduced-motion") {
			return errors.New("svg accessibility violation: @keyframes without prefers-reduced-motion rule")
		}
	}
	return nil
}
