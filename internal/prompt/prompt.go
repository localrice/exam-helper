package prompt

func BuildExamPrompt(pyqText string) string {
	return `
You are an academic exam paper setter.

Previous Year Question Papers:
` + pyqText + `

Task:
Generate a likely practice exam paper based on patterns in previous papers
and coverage of the notes.

Rules:
- Generate original but similar exam-style questions
- Focus on commonly repeated topics
- Keep language formal and exam-oriented

Output format:
- Output in Markdown format
- Use clear sections
- Mention marks per question
- Only output the question paper
- No explanations, no analysis
`
}
