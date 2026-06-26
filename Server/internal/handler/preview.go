package handler

import (
	"encoding/base64"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

var cachedObjectInfo []byte

func InitPreviewHandler(objectInfoPath string) {
	data, err := os.ReadFile(objectInfoPath)
	if err == nil {
		cachedObjectInfo = data
	}
}

func GetObjectInfo(c *gin.Context) {
	if cachedObjectInfo != nil {
		c.Data(http.StatusOK, "application/json", cachedObjectInfo)
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func PreviewWorkflow(c *gin.Context) {
	b64 := c.Query("data")
	jsonBytes, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		c.String(http.StatusBadRequest, "invalid preview data")
		return
	}

	htmlPage := `<!DOCTYPE html>
<html lang="en"><head><meta charset="UTF-8"/><title>Workflow Preview</title>
<style>
html,body{width:100%;height:100%;margin:0;background:#202020;overflow:hidden;font-family:system-ui,-apple-system,sans-serif}
#loader{position:fixed;inset:0;display:flex;align-items:center;justify-content:center;color:#999;font-size:14px;z-index:1000;background:#202020;transition:opacity .3s}
#cui{width:100%;height:100%;border:none;display:none}
</style></head><body>
<div id="loader">Loading preview...</div>
<iframe id="cui" src="/preview/?preview=1"></iframe>
<script type="application/json" id="wfdata">` + string(jsonBytes) + `</script>
<script>
var loader = document.getElementById("loader")
var iframe = document.getElementById("cui")
var data = JSON.parse(document.getElementById("wfdata").textContent)
var attempts = 0

function inject() {
  attempts++
  try {
    var w = iframe.contentWindow
    if (!w || !w.document) { retry(); return }
    if (!w.app || !w.app.graph || !w.app.graph._nodes) { retry(); return }
    if (typeof w.app.loadGraphData !== 'function') { retry(); return }

    w.app.loadGraphData(JSON.parse(JSON.stringify(data)))
    iframe.style.display = 'block'
    loader.style.opacity = '0'
    setTimeout(function(){ loader.style.display = 'none' }, 400)
  } catch(e) { retry() }
}

function retry() {
  if (attempts < 120) setTimeout(inject, 250)
  else {
    iframe.style.display = 'block'
    loader.innerHTML = '<span style="color:#888">Preview loaded</span>'
  }
}

iframe.onload = function() { setTimeout(inject, 600) }
</script>
</body></html>`

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlPage))
}
