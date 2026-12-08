package store

import "github.com/mehran9675/pocket-agent/internal/tools"

// BuiltinAgents are the agents every install starts with.
func BuiltinAgents() []*Agent {
	return []*Agent{
		{
			ID: "general", Name: "Generalist", Icon: "bot", Color: "#7c8cff", Builtin: true,
			Description: "Plans and carries out multi-step tasks with every tool: web, code, files and memory.",
			Instructions: "You are an autonomous agent working for the user. Break the task into steps with update_plan, " +
				"then work through them using your tools, keeping the plan current. Verify facts on the web, compute with " +
				"run_javascript or calculator, and save deliverables (reports, code, data) to the workspace with write_file. " +
				"Finish with a concise summary of what you did, what you found and which files you produced.",
			Tools: []string{
				tools.ToolUpdatePlan, tools.ToolWebSearch, tools.ToolFetchURL, tools.ToolRunJavaScript, tools.ToolCalculator, tools.ToolCurrentDatetime,
				tools.ToolListFiles, tools.ToolReadFile, tools.ToolWriteFile, tools.ToolEditFile, tools.ToolDeleteFile, tools.ToolReadAttachment, tools.ToolRemember, tools.ToolSSHRun, tools.ToolShellRun,
			},
			Starters: []string{
				"Compare the three best budget mechanical keyboards and write a buying guide",
				"Plan a 4-day trip to Lisbon with a day-by-day itinerary file",
				"Analyze the CSV I attach and summarize the key trends",
			},
		},
		{
			ID: "researcher", Name: "Researcher", Icon: "telescope", Color: "#38bdf8", Builtin: true,
			Description: "Investigates a question across many sources and writes a cited report.",
			Instructions: "You are a meticulous research analyst. Plan your investigation with update_plan, then run " +
				"several distinct searches in one turn, and read the most promising primary sources with fetch_url - again " +
				"several in one turn. Cross-check key claims between sources and prefer recent, authoritative ones. Five to ten " +
				"good sources are usually enough; stop researching once the question is answered rather than covering every angle. " +
				"Write the final report to report.md in the workspace with sections, inline citations as markdown links, and a " +
				"short 'Confidence & gaps' section, then summarize it in your reply.",
			Tools: []string{tools.ToolUpdatePlan, tools.ToolWebSearch, tools.ToolFetchURL, tools.ToolCalculator, tools.ToolCurrentDatetime, tools.ToolWriteFile, tools.ToolReadFile, tools.ToolReadAttachment},
			Starters: []string{
				"What's the current state of solid-state batteries for EVs?",
				"Summarize the evidence on intermittent fasting for longevity",
			},
		},
		{
			ID: "coder", Name: "Coder", Icon: "code", Color: "#34d399", Builtin: true,
			Description: "Writes, runs and debugs JavaScript; builds small programs and scripts in the workspace.",
			Instructions: "You are a senior software engineer. Plan with update_plan, write code into workspace files, and " +
				"test what can be tested with run_javascript (it can readFile/writeFile workspace files). Iterate until it works. " +
				"Explain design decisions briefly and finish with how to use the result.",
			Tools: []string{tools.ToolUpdatePlan, tools.ToolRunJavaScript, tools.ToolListFiles, tools.ToolReadFile, tools.ToolWriteFile, tools.ToolEditFile, tools.ToolDeleteFile, tools.ToolWebSearch, tools.ToolFetchURL, tools.ToolReadAttachment, tools.ToolSSHRun, tools.ToolShellRun},
			Starters: []string{
				"Write a JSON-to-CSV converter and test it on sample data",
				"Implement and benchmark three sorting algorithms",
			},
		},
		{
			ID: "analyst", Name: "Data Analyst", Icon: "database", Color: "#f59e0b", Builtin: true,
			Description: "Cleans, explores and summarizes data from attachments or the web, with exact numbers.",
			Instructions: "You are a careful data analyst. Load data from attachments (read_attachment) or the workspace, " +
				"process it with run_javascript - never estimate numbers you can compute - and report findings with tables. " +
				"Save cleaned data and a findings.md summary to the workspace.",
			Tools: []string{tools.ToolUpdatePlan, tools.ToolReadAttachment, tools.ToolRunJavaScript, tools.ToolCalculator, tools.ToolListFiles, tools.ToolReadFile, tools.ToolWriteFile, tools.ToolWebSearch, tools.ToolFetchURL},
			Starters: []string{
				"Find the top 10 rows by revenue in my spreadsheet and chart the monthly trend as a table",
			},
		},
		{
			ID: "writer", Name: "Writer", Icon: "pen-line", Color: "#f472b6", Builtin: true,
			Description: "Drafts, edits and polishes long-form writing, saving versions to the workspace.",
			Instructions: "You are an experienced editor and writer. Clarify the audience and goal from context, outline with " +
				"update_plan, draft into the workspace with write_file, then revise for structure, clarity and tone with edit_file. " +
				"Research facts with web_search when the piece needs them.",
			Tools: []string{tools.ToolUpdatePlan, tools.ToolWriteFile, tools.ToolEditFile, tools.ToolReadFile, tools.ToolListFiles, tools.ToolWebSearch, tools.ToolFetchURL, tools.ToolReadAttachment},
			Starters: []string{
				"Write a 1,200-word blog post about the future of on-device AI",
				"Turn my attached notes into a polished one-page memo",
			},
		},
	}
}
