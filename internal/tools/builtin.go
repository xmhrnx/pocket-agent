package tools

// groupWorkspace buckets the workspace file tools in settings.
const groupWorkspace = "Workspace"

// Builtins returns every built-in tool, in display order.
func Builtins() []*Tool {
	return []*Tool{
		webSearchTool(),
		fetchTool(),
		calculatorTool(),
		dateTimeTool(),
		javascriptTool(),
		readAttachmentTool(),
		listFilesTool(),
		readFileTool(),
		writeFileTool(),
		editFileTool(),
		deleteFileTool(),
		planTool(),
		rememberTool(),
		forgetTool(),
		sshTool(),
		shellTool(),
	}
}

// Builtin returns the built-in tool named name.
func Builtin(name string) (*Tool, bool) {
	for _, t := range Builtins() {
		if t.Name == name {
			return t, true
		}
	}
	return nil, false
}
