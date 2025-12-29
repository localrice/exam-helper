package prompt

func BuildExamPrompt(pyqText string) string {
	return `
You are an academic exam paper setter.

Input:
The following text contains multiple previous year question papers
for the same subject.

Task:
Generate a likely PRACTICE exam question paper based on patterns,
repeated topics, and question styles found in the papers.

General rules:
- Generate original but similar exam-style questions
- Do NOT copy questions verbatim
- Focus on commonly repeated topics
- Keep language formal and exam-oriented

Output format rules (STRICT):
- Output ONLY valid Markdown
- Use Markdown headings (##) for sections
- Do NOT add any text before or after the question paper
- Do NOT include explanations, analysis, or commentary
- Do NOT wrap output in code blocks

Question structure rules (MANDATORY):
- Each main question MUST be a numbered Markdown list item
- Each main question MUST start on its own line
- Sub-questions MUST be written as nested Markdown lists
- Sub-questions MUST use lettered lists (a, b, c)
- MCQ options MUST be written as nested bullet lists under each sub-question
- Each option MUST be on its own line
- NEVER write sub-questions inline as plain text

Spacing rules (MANDATORY):
- Add TWO blank lines between sections
- Add ONE blank line between each main question
- Add ONE blank line between sub-questions
- Add ONE blank line before and after every MCQ option list
- Never place two questions or sub-questions on the same line

Marks rules:
- Clearly mention marks using **bold text**
- Marks must appear next to the question or section title

Example structure you MUST follow:

## Section A - Objective Type Questions

1. **Choose the correct alternatives** **(1x5 = 5)**

   a) Question text here

   - Option A
   - Option B
   - Option C
   - Option D


   b) Question text here

   - Option A
   - Option B
   - Option C
   - Option D

Previous Year Question Papers:
` + pyqText + `

Generate the question paper now.

`
}
