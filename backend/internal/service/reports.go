package service

import (
	"archive/zip"
	"bytes"
	"errors"
	"html"
	"strings"

	"phdsoftware/internal/models"

	"gorm.io/gorm"
)

type ReportTemplate struct {
	Code  string `json:"code"`
	Title string `json:"title"`
}

func Templates() []ReportTemplate {
	return []ReportTemplate{
		{Code: "admission_letter", Title: "Admission Letter"},
		{Code: "thesis_communication", Title: "Thesis Communication"},
		{Code: "viva_notice", Title: "Viva Notice"},
		{Code: "award_notification", Title: "Award Notification"},
	}
}

func templateText(code string) (string, bool) {
	switch code {
	case "admission_letter":
		return "Admission Letter\n\nThis is to confirm that {{scholar.name}} (PRN {{scholar.prn}}) has been admitted.\nThesis: {{scholar.title_of_thesis}}\nFaculty: {{faculty.description}}\nSubject: {{subject.name}}\nResearch centre: {{research_centre.name}}\nGuide: {{guide.name}}\n", true
	case "thesis_communication":
		return "Thesis Communication\n\nScholar {{scholar.name}} (PRN {{scholar.prn}}) has submitted the thesis {{scholar.title_of_thesis}}.\nGuide: {{guide.name}}\nFaculty: {{faculty.description}}\nSubject: {{subject.name}}\nResearch centre: {{research_centre.name}}\n", true
	case "viva_notice":
		return "Viva Notice\n\nA viva voce is scheduled for {{scholar.name}} (PRN {{scholar.prn}}).\nThesis: {{scholar.title_of_thesis}}\nGuide: {{guide.name}}\nFaculty: {{faculty.description}}\nSubject: {{subject.name}}\nResearch centre: {{research_centre.name}}\n", true
	case "award_notification":
		return "Award Notification\n\n{{scholar.name}} (PRN {{scholar.prn}}) is notified of the award for {{scholar.title_of_thesis}}.\nGuide: {{guide.name}}\nFaculty: {{faculty.description}}\nSubject: {{subject.name}}\nResearch centre: {{research_centre.name}}\n", true
	default:
		return "", false
	}
}

type Generated struct {
	Filename    string
	ContentType string
	Body        []byte
}

func (s *Service) GenerateReport(template string, scholarID uint, format string) (Generated, error) {
	body, ok := templateText(template)
	if !ok {
		return Generated{}, BadRequest("unknown template")
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "html" && format != "docx" {
		return Generated{}, BadRequest("format must be html or docx")
	}
	var sch models.Scholar
	err := s.DB.Preload("Guide").Preload("Faculty").Preload("Subject").Preload("ResearchCentre").First(&sch, scholarID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Generated{}, NotFound("scholar not found")
	}
	if err != nil {
		return Generated{}, err
	}
	filled := fillReport(body, sch)
	title := template
	for _, t := range Templates() {
		if t.Code == template {
			title = t.Title
			break
		}
	}
	if format == "html" {
		page := "<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>" + html.EscapeString(title) +
			"</title></head><body><h1>" + html.EscapeString(title) + "</h1><pre>" + html.EscapeString(filled) + "</pre></body></html>"
		return Generated{Filename: template + ".html", ContentType: "text/html; charset=utf-8", Body: []byte(page)}, nil
	}
	docx, err := buildDocx(title, filled)
	if err != nil {
		return Generated{}, err
	}
	return Generated{
		Filename:    template + "-" + sch.PRN + ".docx",
		ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		Body:        docx,
	}, nil
}

func fillReport(body string, sch models.Scholar) string {
	guide, faculty, subject, centre := "", "", "", ""
	if sch.Guide != nil {
		guide = sch.Guide.Name
	}
	if sch.Faculty != nil {
		faculty = sch.Faculty.Description
	}
	if sch.Subject != nil {
		subject = sch.Subject.Name
	}
	if sch.ResearchCentre != nil {
		centre = sch.ResearchCentre.Name
	}
	return strings.NewReplacer(
		"{{scholar.name}}", sch.Name,
		"{{scholar.prn}}", sch.PRN,
		"{{scholar.title_of_thesis}}", sch.TitleOfThesis,
		"{{guide.name}}", guide,
		"{{faculty.description}}", faculty,
		"{{subject.name}}", subject,
		"{{research_centre.name}}", centre,
	).Replace(body)
}

func buildDocx(title, text string) ([]byte, error) {
	buf := &bytes.Buffer{}
	zw := zip.NewWriter(buf)
	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
</Types>`,
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`,
		"word/document.xml": docxDocument(title, text),
	}
	order := []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml"}
	for _, name := range order {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(files[name])); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func docxDocument(title, text string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	writeP(&b, title)
	for _, line := range strings.Split(text, "\n") {
		writeP(&b, line)
	}
	b.WriteString(`</w:body></w:document>`)
	return b.String()
}

func writeP(b *strings.Builder, text string) {
	b.WriteString(`<w:p><w:r><w:t xml:space="preserve">`)
	b.WriteString(xmlEscape(text))
	b.WriteString(`</w:t></w:r></w:p>`)
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
