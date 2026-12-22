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

var (
	pickerPage     = Resource{ID: "abc123", Title: "Weekly update", Path: "Product / Updates"}
	pickerType     = ResourceType{Connector: "Notion", Name: "page"}
	pickerEgnyte   = ResourceType{Connector: "Egnyte", Name: "folder", Plural: "folders"}
	pickerBoard    = ResourceType{Connector: "Monday", Name: "board"}
	pickerGroupTyp = ResourceType{Connector: "Monday", Name: "group"}
)

// resourcePickerCase is one render of a ResourcePicker part and the markup it must and must not
// contain.
type resourcePickerCase struct {
	name    string
	c       templ.Component
	want    []string
	notWant []string
}

// resourcePickerCases cover the picker's own states.
func resourcePickerCases() []resourcePickerCase {
	return []resourcePickerCase{
		{
			name: "empty",
			c:    ResourcePicker(pickerLabel, pickerName, pickerType, &ResourcePickerProps{}),
			want: []string{
				`<input type="hidden" name="update_page_id" value="">`,
				`<label id="update_page_id-label" for="update_page_id">`,
				`aria-haspopup="listbox"`,
				`Choose a Notion page…`,
				`placeholder="Search Notion pages"`, `data-plural="Notion pages"`,
				`form="update_page_id-detached"`,
				`aria-controls="update_page_id-results"`,
			},
			notWant: []string{`hx-get`, `yr-resource-picker-clear`, `yr-resource-picker-manual`},
		},
		{
			name: "selected",
			c: ResourcePicker(pickerLabel, pickerName, pickerType, &ResourcePickerProps{
				Selected: []Resource{pickerPage},
				Results:  ResourceOption(pickerType, pickerPage, &ResourceOptionProps{Selected: true}),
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
			c: ResourcePicker(pickerLabel, pickerName, pickerType, &ResourcePickerProps{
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
			c: ResourcePicker(pickerLabel, pickerName, pickerType, &ResourcePickerProps{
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
			c: ResourcePicker(pickerLabel, pickerName, pickerType, &ResourcePickerProps{
				Disconnected: true,
				ConnectURL:   "/connectors/notion",
			}),
			want: []string{
				`Connect Notion to choose a Notion page.`,
				`href="/connectors/notion"`,
				`>Connect Notion</a>`,
				`aria-disabled="true"`,
			},
			notWant: []string{`<yr-resource-picker`, `role="combobox"`},
		},
	}
}

// resourcePickerPartCases cover the parts a search endpoint renders on their own.
func resourcePickerPartCases() []resourcePickerCase {
	return []resourcePickerCase{
		{
			name: "option default icon and no path",
			c:    ResourceOption(pickerType, Resource{ID: "x", Title: "Loose page"}, &ResourceOptionProps{}),
			want: []string{
				`aria-selected="false"`,
				`lucide-file-text`,
			},
			notWant: []string{`yr-resource-option-path`},
		},
		{
			name: "multiple",
			c: ResourcePicker(pickerLabel, pickerName, pickerType, &ResourcePickerProps{
				Multiple: true,
				Optional: true,
				Selected: []Resource{pickerPage, {ID: "def456", Title: "Roadmap"}},
			}),
			want: []string{
				`data-multiple`,
				`aria-multiselectable="true"`,
				`<input type="hidden" name="update_page_id" value="abc123">` +
					`<input type="hidden" name="update_page_id" value="def456">`,
				`>2 Notion pages</span>`,
				`aria-label="Remove Roadmap"`,
				`yr-resource-picker-chip-template`,
			},
			notWant: []string{`yr-resource-picker-value"`, `yr-resource-picker-clear`},
		},
		{
			name:    "multiple empty",
			c:       ResourcePicker(pickerLabel, pickerName, pickerType, &ResourcePickerProps{Multiple: true}),
			want:    []string{`>Choose Notion pages…</span>`, `<span class="yr-resource-picker-values"></span>`},
			notWant: []string{`type="hidden"`},
		},
		{
			name: "type copy with article and plural",
			c:    ResourcePicker("Client folder", "client_folder", pickerEgnyte, &ResourcePickerProps{}),
			want: []string{`Choose an Egnyte folder…`, `placeholder="Search Egnyte folders"`},
		},
		{
			name: "parent",
			c: ResourcePicker("Group", "group_id", pickerGroupTyp, &ResourcePickerProps{
				Parent: &ResourceParent{Name: "board_id", Type: pickerBoard},
			}),
			want: []string{
				`data-parent="board_id"`,
				`data-parent-placeholder="Choose a Monday board first"`,
				`data-placeholder="Choose a Monday group…"`,
			},
		},
		{
			name: "option type icon and parent id",
			c: ResourceOption(
				ResourceType{Connector: "Egnyte", Name: "folder", Icon: IconFolder()},
				Resource{ID: "/Shared/Acme", Title: "Acme", ParentID: "/Shared"},
				&ResourceOptionProps{},
			),
			want:    []string{`lucide-folder`, `data-parent-id="/Shared"`},
			notWant: []string{`lucide-file-text`},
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

	for _, tt := range append(resourcePickerCases(), resourcePickerPartCases()...) {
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
