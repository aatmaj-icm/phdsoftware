# Report placeholder conventions

Templates: `admission_letter`, `thesis_communication`, `viva_notice`, `award_notification`.

Generate with `POST /api/reports/generate`:

```json
{"template":"admission_letter","scholar_id":1,"format":"html"}
```

`format` is `html` or `docx`. Placeholders are replaced from the scholar and its related rows:

| Placeholder | Source |
| --- | --- |
| `{{scholar.name}}` | scholars.name |
| `{{scholar.prn}}` | scholars.prn |
| `{{scholar.title_of_thesis}}` | scholars.title_of_thesis |
| `{{guide.name}}` | guides.name |
| `{{faculty.description}}` | faculties.description |
| `{{subject.name}}` | subjects.name |
| `{{research_centre.name}}` | research_centres.name |

Missing relations become an empty string. HTML is escaped. DOCX is a minimal Office Open XML package (zip with `word/document.xml`) containing the same filled text.
