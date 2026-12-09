## What
{{.Summary}}
{{- if .HasScreenshots}}

## Screens
{{- range .Commits}}
{{- if .ScreenshotURL}}
### {{.Title}}
![{{.Title}}]({{.ScreenshotURL}})
{{- end}}
{{- end}}
{{- end}}

## Review order
{{- if .ReviewOrder}}
{{.ReviewOrder}}
{{- else}}
{{- range .Commits}}
- {{.What}}: {{.Done}}
{{- end}}
{{- end}}

## Risks
{{- if .IsMissingEnglish}}
- no English block (translation failed)
{{- end}}
{{- if .IsMissingReviewOrder}}
- no review order
{{- end}}
{{- range .UniqueRisks}}
- {{.}}
{{- end}}
{{- if .HasNoRisk}}
- none
{{- end}}

## Verified
```
{{.TestTail}}
```
