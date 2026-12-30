// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"strconv"
	"strings"
)

// Env is what the CSS of a request reads: the options, the text direction
// and the hooks. Its state lives for one request, as PHP's statics do.
type Env struct {
	Options V // the generateblocks option as stored, null for none
	RTL     bool
	Host    Host

	defaults V
	once     map[string]bool
	ids      map[string][]string
	data     Data
	output   []string
	started  bool

	excerpting   map[int64]bool
	looperQueued bool
	gp           *bool
}

// NewEnv is a request's state.
func NewEnv(options V, rtl bool, host Host) *Env {
	return &Env{Options: options, RTL: rtl, Host: host, once: map[string]bool{}, ids: map[string][]string{},
		excerpting: map[int64]bool{}}
}

// Option is generateblocks_get_option().
func (e *Env) Option(name string) V {
	defaults := e.Host.Apply("generateblocks_option_defaults",
		Map("container_width", 1100, "sync_responsive_previews", true, "disable_google_fonts", true))
	if !defaults.Isset(name) {
		return none
	}
	stored := e.Options
	if stored.K != Arr {
		stored = NewArray()
	}
	return ParseArgs(stored, defaults).Get(name)
}

// storeID keeps copies of the block's short name and its id: both are a
// part of the callback's arguments, which the next callback's take the
// place of.
func (e *Env) storeID(block, id string) {
	block = strings.Clone(block)
	e.ids[block] = append(e.ids[block], strings.Clone(id))
}

func (e *Env) idExists(block, id string) bool {
	for _, x := range e.ids[block] {
		if x == id {
			return true
		}
	}
	return false
}

// withGlobalDefaults is generateblocks_with_global_defaults().
func withGlobalDefaults(d V) V {
	names := []string{"display", "flexDirection", "flexWrap", "alignItems", "justifyContent", "columnGap", "rowGap",
		"position", "overflowX", "overflowY", "zindex", "flexGrow", "flexShrink", "flexBasis", "order",
		"marginTop", "marginRight", "marginBottom", "marginLeft", "paddingTop", "paddingRight", "paddingBottom", "paddingLeft",
		"borderSizeTop", "borderSizeRight", "borderSizeBottom", "borderSizeLeft",
		"borderRadiusTopRight", "borderRadiusBottomRight", "borderRadiusBottomLeft", "borderRadiusTopLeft"}
	for _, n := range names {
		d.Set(n, S(""))
		d.Set(n+"Tablet", S(""))
		d.Set(n+"Mobile", S(""))
	}
	d.Set("spacing", NewArray())
	d.Set("marginUnit", S("px"))
	d.Set("paddingUnit", S("px"))
	d.Set("borderRadiusUnit", S("px"))
	d.Set("sizing", NewArray())
	d.Set("useGlobalMaxWidth", B(false))
	d.Set("typography", NewArray())
	d.Set("iconStyles", NewArray())
	d.Set("borders", NewArray())
	return d
}

// Defaults is generateblocks_get_block_defaults().
func (e *Env) Defaults() V {
	if e.defaults.K == Arr {
		return e.defaults
	}
	d := Map(
		"container", withGlobalDefaults(containerDefaults(e.blockContainerWidth())),
		"buttonContainer", withGlobalDefaults(buttonContainerDefaults()),
		"button", withGlobalDefaults(buttonDefaults()),
		"gridContainer", withGlobalDefaults(gridDefaults()),
		"headline", withGlobalDefaults(headlineDefaults()),
		"image", withGlobalDefaults(imageDefaults()),
	)
	// The plugin's own generateblocks_defaults filters: Query Loop's, then dynamic content's.
	c := d.Get("container")
	c.Set("isQueryLoopItem", B(false))
	c.Set("isPagination", B(false))
	d.Get("gridContainer").Set("isQueryLoop", B(false))
	d.Get("buttonContainer").Set("isPagination", B(false))
	c.Set("useDynamicData", B(false))
	c.Set("dynamicContentType", S(""))
	c.Set("dynamicLinkType", S(""))
	e.defaults = e.Host.Apply("generateblocks_defaults", d)
	return e.defaults
}

// shapeDefaults are generateblocks_get_default_styles()'s shape divider.
func (e *Env) shapeDefaults() V {
	return e.defaultStyles().At("container", "shapeDividers")
}

// defaultStyles is generateblocks_get_default_styles(): with GeneratePress
// active it also has the headline styles of the theme's typography.
func (e *Env) defaultStyles() V {
	styles := Map(
		"button", Map("backgroundColor", "#0366d6", "textColor", "#ffffff", "backgroundColorHover", "#222222", "textColorHover", "#ffffff",
			"spacing", Map("paddingTop", "15px", "paddingRight", "20px", "paddingBottom", "15px", "paddingLeft", "20px"), "display", "inline-flex"),
		"container", Map("gridItemPaddingTop", "", "gridItemPaddingRight", "", "gridItemPaddingBottom", "", "gridItemPaddingLeft", "",
			"bgImageSize", "full", "shapeDividers", Map("shape", "gb-waves-1", "location", "bottom", "height", 200, "heightTablet", "",
				"heightMobile", "", "width", 100, "widthTablet", "", "widthMobile", "", "flipHorizontally", false, "zindex", "",
				"color", "#000000", "colorOpacity", 1)),
	)
	if e.generatePress() {
		styles.Set("headline", e.headlineStyles())
	}
	return e.Host.Apply("generateblocks_default_block_styles", styles)
}

// lt is PHP 8's $v < $n for a number n.
func lt(v V, n int64) bool {
	switch v.K {
	case Null, Bool:
		return !Truthy(v) && n != 0
	case Arr:
		return false
	}
	if v.IsNumeric() {
		return v.Float() < float64(n)
	}
	return v.String() < strconv.FormatInt(n, 10)
}

func gt(v V, n int64) bool {
	switch v.K {
	case Null, Bool:
		return Truthy(v) && n == 0
	case Arr:
		return true
	}
	if v.IsNumeric() {
		return v.Float() > float64(n)
	}
	return v.String() > strconv.FormatInt(n, 10)
}

func blockVersion(s V) V {
	if v := s.Get("blockVersion"); Truthy(v) {
		return v
	}
	return I(1)
}

func absint(v V) V {
	n := v.Int()
	if n < 0 {
		n = -n
	}
	return I(n)
}
