package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestPlaygroundMockBrowser(t *testing.T) {
	if os.Getenv("WORKFLOWX_BROWSER_TEST") != "1" {
		t.Skip("Run explicitly against the built frontend and isolated mock HTTP server")
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(wd, "../../.."))
	dist := filepath.Join(root, "frontend", "dist")
	if _, err := os.Stat(filepath.Join(dist, "index.html")); err != nil {
		t.Fatal("Build the customized frontend first")
	}
	old := cachedObjectInfo
	defer func() { cachedObjectInfo = old }()
	InitPreviewHandler(filepath.Join(root, "Server", "preview", "object_info.json"))
	router := gin.New()
	router.GET("/api/v1/preview/workflow", PreviewWorkflow)
	router.GET("/preview/*filepath", func(c *gin.Context) {
		if c.Param("filepath") == "/api/object_info" {
			GetObjectInfo(c)
			return
		}
		c.Request.URL.Path = strings.TrimPrefix(c.Request.URL.Path, "/preview")
		http.FileServer(http.Dir(dist)).ServeHTTP(c.Writer, c.Request)
	})
	router.GET("/", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html", []byte(`<!doctype html><iframe id="editor" style="width:100vw;height:90vh" src="/api/v1/preview/workflow?mode=playground"></iframe><script>
const frame=document.getElementById('editor');const pending=new Map();let counter=0;
window.rpc=(action,payload)=>new Promise((resolve,reject)=>{const id='test-'+(++counter);pending.set(id,{resolve,reject});frame.contentWindow.postMessage({type:'workflow-preview/request',requestId:id,action,payload},location.origin)});
window.addEventListener('message',e=>{if(e.source!==frame.contentWindow||e.origin!==location.origin)return;const m=e.data;if(m.type==='workflow-preview/ready')window.editorReady=true;if(m.type==='workflow-preview/response'){const p=pending.get(m.requestId);if(!p)return;pending.delete(m.requestId);m.ok?p.resolve(m.result):p.reject(new Error(m.error))}});
</script>`))
	})
	server := httptest.NewServer(router)
	defer server.Close()
	script := `
import assert from 'node:assert/strict';
import { chromium } from '@playwright/test';
const origin=process.argv[1];
const browser=await chromium.launch({headless:true,channel:'msedge'});
try {
 const page=await browser.newPage();
 const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.route('**/*',route=>new URL(route.request().url()).origin===origin?route.continue():route.fulfill({status:200,contentType:'application/json',body:'{}'}));
 await page.goto(origin);
 await page.waitForFunction(()=>window.editorReady===true,{},{timeout:45000}).catch(e=>{throw new Error(e.message+'; page errors: '+errors.join('; '))});
 const call=(action,payload)=>page.evaluate(({action,payload})=>window.rpc(action,payload),{action,payload});
 const empty=await call('loadWorkflow',{draft_id:'smoke',workflow:{version:0.4,last_node_id:0,last_link_id:0,nodes:[],links:[],groups:[]}});
 assert.equal(empty.workflow.nodes.length,0);
 assert.equal(empty.frontend_version,'1.57.0');
 const generated=await call('applyWorkflow',{draft_id:'smoke',revision:empty.revision,workflow:{'1':{class_type:'EmptyLatentImage',inputs:{width:512,height:512,batch_size:1}}}});
 assert.equal(generated.workflow.nodes.length,1);
 assert.equal(generated.prompt['1'].inputs.width,512);
 const edited=await call('applyGraphOperations',{draft_id:'smoke',revision:generated.revision,operations:[{op:'set_widget',node_id:'1',widget_name:'width',value:768}]});
 assert.equal(edited.prompt['1'].inputs.width,768);
 await assert.rejects(call('applyGraphOperations',{draft_id:'smoke',revision:empty.revision,operations:[{op:'set_widget',node_id:'1',widget_name:'width',value:1024}]}));
 const final=await call('getGraphSnapshot');assert.equal(final.prompt['1'].inputs.width,768);
 console.log('MOCK BROWSER PASSED: editor bootstrap, GUI/API loading, named edits, stale revision protection, frontend 1.57.0');
} finally { await browser.close() }
`
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, "node", "--input-type=module", "-e", script, server.URL)
	command.Dir = filepath.Join(root, "frontend")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("Mock browser: %v\n%s", err, output)
	}
	fmt.Print(string(output))
}
