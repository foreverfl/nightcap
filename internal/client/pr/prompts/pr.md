{{if .Before}}## Before
{{.Before}}

## After
{{.After}}

{{end}}## What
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
{{- if .FailedTranslationLang}}
- no {{.FailedTranslationLang}} block (translation failed)
{{- end}}
{{- if .IsPlanTextUntranslated}}
- plan text not translated
{{- end}}
{{- if .IsMissingReviewOrder}}
- no review order
{{- end}}
{{- if .IsMissingBeforeAfter}}
- no before and after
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
