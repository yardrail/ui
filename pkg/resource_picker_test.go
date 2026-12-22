package ui

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
)

const (
	pickerLabel = "Update page"
	pickerName  = "update_page_id"
)

var pickerPage = Resource{ID: "abc123", Title: "Weekly update", Path: "Product / Updates"}

// resourcePickerCase is one render of a ResourcePicker part and the markup it must and must not
// contain.
type resourcePickerCase struct {
	name    string
	c       templ.Component
	want    []string
	notWant []string
}

func resourcePickerCases() []resourcePickerCase {
	return []resourcePickerCase{
		{
			name: "empty",
			c:    ResourcePicker(pickerLabel, pickerName, &ResourcePickerProps{ConnectorName: "Notion"}),
			want: []string{
				`<input type="hidden" name="update_page_id" value="">`,
				`<label id="update_page_id-label" for="update_page_id">`,
				`aria-haspopup="listbox"`,
				`Choose from Notion…`,
				`placeholder="Search Notion"`,
				`form="update_page_id-detached"`,
				`aria-controls="update_page_id-results"`,
			},
			notWant: []string{`hx-get`, `yr-resource-picker-clear`, `yr-resource-picker-manual`},
		},
		{
			name: "selected",
			c: ResourcePicker(pickerLabel, pickerName, &ResourcePickerProps{
				Selected: &pickerPage,
				Results:  ResourceOption(pickerPage, &ResourceOptionProps{Selected: true}),
			}),
			want: []string{
				`value="abc123"`,
				`<span class="yr-resource-picker-title">Weekly update</span>`,
				`<span class="yr-resource-picker-placeholder" hidden>`,
				`aria-selected="true"`,
				`data-value="abc123"`,
			},
		},
		{
			name: "server search",
			c: ResourcePicker(pickerLabel, pickerName, &ResourcePickerProps{
				SearchURL: "/connectors/notion/resources",
				Attrs:     templ.Attributes{"hx-vals": `{"type":"page"}`},
			}),
			want: []string{
				`hx-get="/connectors/notion/resources"`,
				`hx-target="#update_page_id-results"`,
				`hx-trigger="input changed delay:250ms, search"`,
				`hx-vals=`,
			},
		},
		{
			name: "optional manual hint error",
			c: ResourcePicker(pickerLabel, pickerName, &ResourcePickerProps{
				Optional:    true,
				ManualEntry: true,
				Hint:        "Pick a page.",
				Error:       "Required.",
			}),
			want: []string{
				`Update page (optional)`,
				`aria-label="Clear Update page"`,
				`Paste a link or ID`,
				`aria-describedby="update_page_id-hint update_page_id-error"`,
				`aria-invalid="true"`,
				`yr-field--invalid`,
			},
		},
		{
			name: "disconnected",
			c: ResourcePicker(pickerLabel, pickerName, &ResourcePickerProps{
				ConnectorName: "Notion",
				Disconnected:  true,
				ConnectURL:    "/connectors/notion",
			}),
			want:    []string{`Notion isn't connected yet.`, `href="/connectors/notion"`, `aria-disabled="true"`},
			notWant: []string{`<yr-resource-picker`, `role="combobox"`},
		},
		{
			name: "option default icon and no path",
			c:    ResourceOption(Resource{ID: "x", Title: "Loose page"}, &ResourceOptionProps{}),
			want: []string{
				`aria-selected="false"`,
				`lucide-file-text`,
			},
			notWant: []string{`yr-resource-option-path`},
		},
		{
			name: "error message",
			c:    ResourcePickerMessage("Notion didn't respond.", &ResourcePickerMessageProps{Error: true}),
			want: []string{`yr-resource-picker-message--error`, `role="presentation"`},
		},
	}
}

func TestRenderResourcePicker(t *testing.T) {
	t.Parallel()

	for _, tt := range resourcePickerCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			html := renderString(t, tt.c)
			writeClassCoverage(t, "resource_picker", strings.ReplaceAll(tt.name, " ", "-"), html)

			for _, want := range tt.want {
				if !strings.Contains(html, want) {
					t.Errorf("render is missing %s:\n%s", want, html)
				}
			}

			for _, nw := range tt.notWant {
				if strings.Contains(html, nw) {
					t.Errorf("render unexpectedly contains %s:\n%s", nw, html)
				}
			}
		})
	}
}
