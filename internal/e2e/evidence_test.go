package e2e_test

func evidenceDocument(blocks string) string {
	return `{
  "title": "two shapes for the component",
  "decisions": [
    {
      "id": "q-1",
      "question": "which shape should the component take",
      "mode": "single-choice",
      "options": [{"label": "as a prop", "meaning": "options are data"}, {"label": "as children", "meaning": "options are elements"}],
      "evidence": ` + blocks + `
    }
  ]
}`
}
