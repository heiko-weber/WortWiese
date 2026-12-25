package web

import "embed"

//go:embed templates/index.html static/css/app.css static/js/app.js
var Assets embed.FS
