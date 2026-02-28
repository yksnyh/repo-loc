package model

type Language string

const (
	LangPlainText Language = "plain"

	LangJava       Language = "java"
	LangKotlin     Language = "kotlin"
	LangSwift      Language = "swift"
	LangJSP        Language = "jsp"
	LangXML        Language = "xml"
	LangHTML       Language = "html"
	LangTypeScript Language = "typescript"
	LangJavaScript Language = "javascript"
	LangJSON       Language = "json"
	LangYAML       Language = "yaml"
)

type Mode string

const (
	ModeFile Mode = "file"
	ModeFunc Mode = "func"
)
