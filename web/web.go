// Package web holds the website's files. They are plain HTML, CSS and JavaScript.
package web

import "embed"

//go:embed index.html icon.svg style.css app.js vendor
var Files embed.FS
