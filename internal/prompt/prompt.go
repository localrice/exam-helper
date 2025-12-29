package prompt

func BuildExamPrompt(notesText string, pyqText string) string {
	return `
You are an academic exam paper setter.

Notes:
` + notesText + `

Previous Year Question Papers:
` + pyqText + `

Task:
Generate a likely practice exam paper based on patterns in previous papers
and coverage of the notes.
There are multiple question papers given to you for reference.
`
}
