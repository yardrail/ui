package main

// resourcePickerExamples covers the empty, selected, optional, manual-entry, server-search,
// error and disconnected states, several resource types, a picker scoped by a parent picker, multiple selection, the
// fragments a search endpoint returns, and the picker in the install flow's inputs step.
func resourcePickerExamples() []Example {
	return []Example{
		{Name: exampleDefault, Component: resourcePickerDefault(), DisplayURL: ""},
		{Name: "selected", Component: resourcePickerSelected(), DisplayURL: ""},
		{Name: "optional", Component: resourcePickerOptional(), DisplayURL: ""},
		{Name: "manual-entry", Component: resourcePickerManualEntry(), DisplayURL: ""},
		{Name: "types", Component: resourcePickerTypes(), DisplayURL: ""},
		{Name: "dependent", Component: resourcePickerDependent(), DisplayURL: ""},
		{Name: "multiple", Component: resourcePickerMultiple(), DisplayURL: ""},
		{Name: "server-search", Component: resourcePickerServerSearch(), DisplayURL: ""},
		{Name: "error", Component: resourcePickerError(), DisplayURL: ""},
		{Name: "disconnected", Component: resourcePickerDisconnected(), DisplayURL: ""},
		{Name: "search-responses", Component: resourcePickerResponses(), DisplayURL: ""},
		{Name: "install-step", Component: resourcePickerInstallStep(), DisplayURL: ""},
	}
}
