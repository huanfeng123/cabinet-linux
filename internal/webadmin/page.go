package webadmin

import (
	_ "embed"
	"html/template"
)

//go:embed assets/page.html
var pageHTML string

//go:embed assets/app.js
var appJS string

//go:embed assets/style.css
var styleCSS string

var page = template.Must(template.New("admin").Parse(pageHTML))
