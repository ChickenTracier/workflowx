package handler

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"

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

func ProxyToBackend(c *gin.Context) {
	backend := c.Request.Header.Get("X-Preview-Backend")
	if backend == "" {
		backend = c.Query("__backend")
	}
	if backend == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing backend"})
		return
	}

	if strings.Contains(c.Request.URL.Path, "/prompt") && c.Request.Method == "POST" {
		log.Printf("[proxy] POST /prompt → %s", backend)
	}

	target, err := url.Parse(strings.TrimRight(backend, "/"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "invalid backend url"})
		return
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Director = func(req *http.Request) {
		req.URL.Scheme = target.Scheme
		req.URL.Host = target.Host
		path := strings.TrimPrefix(c.Request.URL.Path, "/preview")
		req.URL.Path = path
		req.URL.RawPath = ""
		raw := strings.TrimPrefix(c.Request.URL.RawPath, "/preview")
		if raw != "" && raw != path {
			req.URL.RawPath = raw
		}
		q := c.Request.URL.Query()
		q.Del("__backend")
		req.URL.RawQuery = q.Encode()
		req.Host = target.Host

		for key, values := range c.Request.Header {
			kl := strings.ToLower(key)
			if kl == "x-preview-backend" || kl == "host" || kl == "content-type" {
				continue
			}
			for _, v := range values {
				req.Header.Set(key, v)
			}
		}
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Del("Access-Control-Allow-Origin")
		resp.Header.Del("Access-Control-Allow-Methods")
		resp.Header.Del("Access-Control-Allow-Headers")
		return nil
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		c.JSON(http.StatusBadGateway, gin.H{"error": "cannot connect to backend: " + err.Error()})
	}

	proxy.ServeHTTP(c.Writer, c.Request)
}

func PreviewWorkflow(c *gin.Context) {
	b64 := c.Query("data")
	backend := c.Query("backend")
	playground := c.Query("mode") == "playground"

	jsonBytes, err := base64.StdEncoding.DecodeString(b64)
	if playground && b64 == "" {
		jsonBytes = []byte(`{"last_node_id":0,"last_link_id":0,"nodes":[],"links":[],"groups":[],"version":0.4}`)
		err = nil
	}
	if err != nil {
		c.String(http.StatusBadRequest, "invalid preview data")
		return
	}
	var workflow any
	if err := json.Unmarshal(jsonBytes, &workflow); err != nil {
		c.String(http.StatusBadRequest, "invalid workflow JSON")
		return
	}
	jsonBytes, err = json.Marshal(workflow)
	if err != nil {
		c.String(http.StatusBadRequest, "invalid workflow JSON")
		return
	}

	backendJSON, _ := json.Marshal(backend)

	previewSrc := "/preview/?preview=1"
	if playground {
		previewSrc = "/preview/?playground=1"
	}
	if backend != "" {
		previewSrc += "&__backend=" + url.QueryEscape(backend)
	}
	if c.Query("__direct") == "1" {
		previewSrc += "&__direct=1"
	}

	htmlPage := `<!DOCTYPE html>
<html lang="en"><head><meta charset="UTF-8"/><title>Workflow Preview</title>
<style>
html,body{width:100%;height:100%;margin:0;background:#202020;overflow:hidden;font-family:system-ui,-apple-system,sans-serif}
#loader{position:fixed;inset:0;display:flex;align-items:center;justify-content:center;color:#999;font-size:14px;z-index:1000;background:#202020;transition:opacity .3s}
#cui{width:100%;height:100%;border:none;display:none}
#toolbar{position:fixed;top:0;left:0;right:0;z-index:2000;display:none;align-items:center;padding:6px 12px;background:#1a1a1a;border-bottom:1px solid #333}
#toolbar .lgroup{display:flex;align-items:center;gap:8px;min-width:0;flex:1}
#toolbar .cgroup{display:flex;align-items:center;gap:4px;flex-shrink:0}
#toolbar .dot{width:8px;height:8px;border-radius:50%;flex-shrink:0}
#toolbar .dot.green{background:#4ade80}
#toolbar .dot.red{background:#ef4444}
#toolbar .dot.gray{background:#666}
#toolbar .addr{color:#999;font-size:12px;flex:1;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
#toolbar button{padding:4px 10px;border-radius:4px;border:1px solid #444;background:#333;color:#ccc;font-size:12px;cursor:pointer;transition:background .2s}
#toolbar button:hover{background:#555}
#toolbar button.run{background:#4ade80;border-color:#4ade80;color:#000}
#toolbar button.run:hover{background:#22c55e}
#toolbar button.qf{background:#a78bfa;border-color:#a78bfa;color:#000}
#toolbar button.qf:hover{background:#8b5cf6}
#toolbar button:disabled{opacity:.4;cursor:not-allowed}
</style></head><body>
<div id="toolbar">
  <div class="lgroup">
    <span class="dot gray" id="tdot"></span>
    <span class="addr" id="taddr">` + strings.TrimPrefix(string(backendJSON), `"`) + `</span>
  </div>
  <div class="cgroup">
    <button class="run" id="btnrun" disabled>▶ Run</button>
    <button class="qf" id="btnqf" disabled>▶▶ Front</button>
    <span id="tstatus" style="color:#9ca3af;font-size:11px;min-width:60px;text-align:center"></span>
  </div>
</div>
<div id="loader">Loading preview...</div>
<iframe id="cui" src="` + previewSrc + `"></iframe>
<script type="application/json" id="wfdata">` + string(jsonBytes) + `</script>
<script>
var loader = document.getElementById("loader")
var iframe = document.getElementById("cui")
var data = JSON.parse(document.getElementById("wfdata").textContent)
var backend = ` + string(backendJSON) + `
var connected = false
var injected = false
var attempts = 0
var bridgeReady = false
var parentOrigin = null
var pendingRequests = new Set()

try {
  if (document.referrer) parentOrigin = new URL(document.referrer).origin
} catch(e) {}

function announceBridgeReady() {
  if (bridgeReady && injected && parentOrigin && window.parent !== window) {
    window.parent.postMessage({ type: 'workflow-preview/ready' }, parentOrigin)
  }
}

window.addEventListener('message', function(event) {
  var message = event.data
  if (!message || typeof message !== 'object') return

  if (event.source === window.parent && event.origin === parentOrigin) {
    if (message.type !== 'workflow-preview/request' || typeof message.requestId !== 'string' || !message.requestId) return
    if (!['refreshMissingModels','applyInstalledModel','getGraphSnapshot','getNodeCatalog','loadWorkflow','applyGraphOperations','applyWorkflow'].includes(message.action)) return
    if (pendingRequests.has(message.requestId)) return
    pendingRequests.add(message.requestId)
    iframe.contentWindow.postMessage(message, window.location.origin)
    return
  }

  if (event.source !== iframe.contentWindow || event.origin !== window.location.origin) return
  if (message.type === 'workflow-preview/ready') {
    bridgeReady = true
    announceBridgeReady()
    return
  }
  if (message.type === 'workflow-preview/event') {
    if (parentOrigin && window.parent !== window) window.parent.postMessage(message, parentOrigin)
    return
  }
  if (message.type !== 'workflow-preview/response' || typeof message.requestId !== 'string' || !pendingRequests.has(message.requestId)) return
  pendingRequests.delete(message.requestId)
  if (parentOrigin && window.parent !== window) window.parent.postMessage(message, parentOrigin)
})

if (backend) {
  window.__PREVIEW_BACKEND__ = backend
  sessionStorage.setItem('preview_backend', backend)
  console.log('[preview] SET __PREVIEW_BACKEND__ + sessionStorage:', backend)
} else {
  sessionStorage.removeItem('preview_backend')
  window.__PREVIEW_BACKEND__ = null
}

function updateToolbar() {
  var toolbar = document.getElementById("toolbar")
  var dot = document.getElementById("tdot")
  var addr = document.getElementById("taddr")
  var status = document.getElementById("tstatus")
  var btnRun = document.getElementById("btnrun")
  var btnQf = document.getElementById("btnqf")

  if (!backend) {
    toolbar.style.display = 'none'
    return
  }
  toolbar.style.display = 'flex'
  addr.textContent = backend

  if (status) status.textContent = ''

  if (connected && injected) {
    dot.className = 'dot green'
    btnRun.disabled = false
    btnQf.disabled = false
    if (status) { status.textContent = 'Ready'; status.style.color = '#9ca3af' }
  } else if (connected) {
    dot.className = 'dot green'
    btnRun.disabled = true
    btnQf.disabled = true
  } else {
    dot.className = 'dot red'
    btnRun.disabled = true
    btnQf.disabled = true
  }
}

function registerExecEvents(w) {
  var api = w.app.api
  if (!api) { console.warn('[preview] api not available for events'); return }

  function setStatus(txt, color) {
    var s = document.getElementById('tstatus')
    if (!s) return
    s.textContent = txt
    if (color) s.style.color = color
  }

  try {
    api.addEventListener('status', function(ev) {
      var st = ev.detail
      if (!st) return
      var pending = st.exec_info ? st.exec_info.queue_remaining : undefined
      if (typeof pending === 'number') {
        setStatus('Queue: ' + pending, '#fbbf24')
      }
    })

    api.addEventListener('execution_start', function(ev) {
      console.log('[preview] execution_start:', ev.detail)
      setStatus('Running...', '#60a5fa')
      var dot = document.getElementById('tdot')
      if (dot) dot.className = 'dot green'
    })

    api.addEventListener('executing', function(ev) {
      var nodeId = ev.detail
      if (nodeId) {
        var w2 = iframe.contentWindow
        if (w2 && w2.app && w2.app.graph) {
          var node = w2.app.graph._nodes_by_id[nodeId]
          if (node && node.title) setStatus('Exec: ' + node.title, '#60a5fa')
          else if (node) setStatus('Exec: node ' + nodeId, '#60a5fa')
        }
      }
    })

    api.addEventListener('progress', function(ev) {
      var p = ev.detail
      if (p && p.value !== undefined && p.max !== undefined) {
        setStatus('Running ' + Math.round(p.value * 100 / p.max) + '%', '#60a5fa')
      }
    })

    api.addEventListener('execution_success', function(ev) {
      console.log('[preview] execution_success:', ev.detail)
      setStatus('Done', '#4ade80')
      var dot = document.getElementById('tdot')
      if (dot) dot.className = 'dot green'
      setTimeout(function() {
        var s = document.getElementById('tstatus')
        if (s && s.textContent === 'Done') { s.textContent = 'Ready'; s.style.color = '#9ca3af' }
      }, 4000)
    })

    api.addEventListener('execution_error', function(ev) {
      console.error('[preview] execution_error:', ev.detail)
      setStatus('Error', '#ef4444')
      var dot = document.getElementById('tdot')
      if (dot) dot.className = 'dot red'
      if (ev.detail) showWarning('Execution error: ' + JSON.stringify(ev.detail).slice(0, 200))
    })
  } catch(e) {
    console.warn('[preview] event registration failed:', e)
  }
}

document.getElementById("btnrun").onclick = function() {
  var w = iframe.contentWindow
  console.log('[preview] btnrun clicked')
  if (!w || !w.app || typeof w.app.queuePrompt !== 'function') {
    showWarning('App not ready')
    return
  }
  var s = document.getElementById('tstatus')
  if (s) { s.textContent = 'Queueing...'; s.style.color = '#fbbf24' }
  var timed = false
  var t = setTimeout(function() {
    timed = true
    console.warn('[preview] queuePrompt timed out after 15s')
    showWarning('Queue timed out — check backend is running')
  }, 15000)
  var p = w.app.queuePrompt(0)
  if (p && typeof p.then === 'function') {
    p.then(function(r) {
      clearTimeout(t)
      if (timed) return
      console.log('[preview] queuePrompt resolved:', r)
      if (r === false) { showWarning('Queue busy, already processing'); if (s) { s.textContent = 'Busy'; s.style.color = '#fbbf24' } }
    }).catch(function(e) {
      clearTimeout(t)
      console.error('[preview] queuePrompt rejected:', e)
      showWarning('Queue failed: ' + (e.message || String(e)))
      if (s) { s.textContent = 'Error'; s.style.color = '#ef4444' }
    })
  } else {
    console.log('[preview] queuePrompt returned:', p)
  }
}

document.getElementById("btnqf").onclick = function() {
  var w = iframe.contentWindow
  console.log('[preview] btnqf clicked')
  if (!w || !w.app || typeof w.app.queuePrompt !== 'function') {
    showWarning('App not ready')
    return
  }
  var s = document.getElementById('tstatus')
  if (s) { s.textContent = 'Queueing (front)...'; s.style.color = '#fbbf24' }
  var timed = false
  var t = setTimeout(function() {
    timed = true
    console.warn('[preview] queuePrompt timed out after 15s')
    showWarning('Queue timed out — check backend is running')
  }, 15000)
  var p = w.app.queuePrompt(-1)
  if (p && typeof p.then === 'function') {
    p.then(function(r) {
      clearTimeout(t)
      if (timed) return
      console.log('[preview] queuePrompt resolved:', r)
      if (r === false) { showWarning('Queue busy, already processing'); if (s) { s.textContent = 'Busy'; s.style.color = '#fbbf24' } }
    }).catch(function(e) {
      clearTimeout(t)
      console.error('[preview] queuePrompt rejected:', e)
      showWarning('Queue failed: ' + (e.message || String(e)))
      if (s) { s.textContent = 'Error'; s.style.color = '#ef4444' }
    })
  } else {
    console.log('[preview] queuePrompt returned:', p)
  }
}

// btndisc removed — handled by WorkflowPreview.vue disconnect button

function inject() {
  attempts++
  try {
    var w = iframe.contentWindow
    if (!w || !w.document) { retry(); return }
    if (!w.app) { retry(); return }
    if (typeof w.app.loadGraphData !== 'function' || !w.app.isGraphReady) { retry(); return }

    console.log('[preview] inject: graph ready, loading graph data')
    Promise.resolve(w.app.isApiJson(data) ? w.app.loadApiJson(data, 'WorkflowX.json') : w.app.loadGraphData(JSON.parse(JSON.stringify(data)))).then(function() {
      injected = true
      if (backend) connected = true
      iframe.style.display = 'block'
      loader.style.opacity = '0'
      setTimeout(function(){ loader.style.display = 'none' }, 400)
      updateToolbar()
      announceBridgeReady()
      if (backend) {
        console.log('[preview] registering exec events')
        var fetchStr = String(w.fetch)
        var isMocked = fetchStr.indexOf('PASS') > -1 || fetchStr.indexOf('__PREVIEW_BACKEND__') > -1
        console.log('[preview] iframe fetch mocked:', isMocked, '— backend in interceptor:', fetchStr.indexOf('__PREVIEW_BACKEND__') > -1 ? 'YES (will bypass)' : 'NO')
        if (isMocked && fetchStr.indexOf('__PREVIEW_BACKEND__') === -1) {
          console.error('[preview] INTERCEPTOR DID NOT DETECT BACKEND — fetching will be mocked!')
          showWarning('Preview: backend not detected by interceptor. Try refreshing.')
        }
        setTimeout(checkNodes, 2000)
        setTimeout(function() { registerExecEvents(w) }, 3000)
      }
    }).catch(function(e) {
      console.error('[preview] graph injection failed:', e)
      showWarning('Workflow loading failed: ' + (e.message || String(e)))
    })
  } catch(e) { retry() }
}

function extractClassTypes(obj, seen) {
  if (!obj || typeof obj !== 'object') return
  if (Array.isArray(obj)) { obj.forEach(function(v) { extractClassTypes(v, seen) }); return }
  if (obj.class_type) seen.add(obj.class_type)
  Object.keys(obj).forEach(function(k) { extractClassTypes(obj[k], seen) })
}

function checkNodes() {
  if (!backend) return
  fetch('/preview/api/object_info', { headers: { 'X-Preview-Backend': backend } })
    .then(function(r) { return r.json() })
    .then(function(objInfo) {
      var classTypes = new Set()
      extractClassTypes(data, classTypes)
      var missing = []
      classTypes.forEach(function(ct) {
        if (!objInfo[ct]) missing.push(ct)
      })
      if (missing.length > 0) {
        showWarning('Missing nodes on remote: ' + missing.join(', '))
      }
    })
    .catch(function(e) {
      showWarning('Cannot check nodes: ' + (e.message || 'connection failed'))
    })
}

function showWarning(msg) {
  var w = document.getElementById('warn')
  if (w) { w.textContent = msg; w.style.display = 'block'; return }
  var el = document.createElement('div')
  el.id = 'warn'
  el.style.cssText = 'position:fixed;top:40px;left:12px;z-index:2001;padding:6px 12px;background:#7c2d12;color:#fca5a5;font-size:12px;border-radius:4px;max-width:400px;display:block'
  el.textContent = msg
  document.body.appendChild(el)
}

function retry() {
  if (attempts < 120) setTimeout(inject, 250)
  else {
    iframe.style.display = 'block'
    loader.innerHTML = '<span style="color:#888">Preview loaded</span>'
    updateToolbar()
  }
}

updateToolbar()
iframe.onload = function() { setTimeout(inject, 600) }
</script>
</body></html>`

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlPage))
}
