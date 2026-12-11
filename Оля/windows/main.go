package main

import (
 "embed"
 "fmt"
 "io/fs"
 "net"
 "net/http"
 "net/url"
 "strings"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "time"
)

//go:embed web/*
var assets embed.FS

const address = "127.0.0.1:18736"
const home = "http://" + address + "/"

func open() error {
 for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
  if root == "" { continue }
  for _, sub := range []string{"Microsoft/Edge/Application/msedge.exe","Google/Chrome/Application/chrome.exe"} {
   p := filepath.Join(root, filepath.FromSlash(sub))
   if _, err := os.Stat(p); err == nil {
    if err := exec.Command(p, "--app="+home).Start(); err == nil { return nil }
   }
  }
 }
 return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", home).Start()
}
func main() {
 files, err := fs.Sub(assets,"web")
 if err != nil { panic(err) }
 l, err := net.Listen("tcp",address)
 if err != nil {
  c:=http.Client{Timeout:2*time.Second}
  r,e:=c.Get(home+"__budget_status")
  if e==nil { r.Body.Close(); if r.Header.Get("X-Moy-Budget")=="5.2" { _=open(); return } }
  fmt.Println("Port 18736 is busy. Close the previous Moy Budget window and its console, then restart.");fmt.Scanln();return
 }
 mux:=http.NewServeMux()
 mux.HandleFunc("/__budget_status",func(w http.ResponseWriter,r *http.Request){w.Header().Set("X-Moy-Budget","5.2");w.WriteHeader(http.StatusNoContent)})
 mux.HandleFunc("/public-json",func(w http.ResponseWriter,r *http.Request){
  if r.Host!=address||r.Method!="GET"||r.Header.Get("Sec-Fetch-Site")=="cross-site" {http.Error(w,"Forbidden",403);return}
  target:=r.URL.Query().Get("url")
  u,e:=url.Parse(target)
  if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||len(target)>4096 {http.Error(w,"Invalid address",400);return}
  h,p:=u.Hostname(),u.Path
  allowed:=(h=="nominatim.openstreetmap.org"&&p=="/search")||((h=="overpass-api.de"||h=="overpass.private.coffee")&&p=="/api/interpreter")||(h=="prices.openfoodfacts.org"&&(p=="/api/v1/products"||p=="/api/v1/prices"))||(h=="world.openfoodfacts.org"&&strings.HasPrefix(p,"/api/v2/product/")&&strings.HasSuffix(p,".json"))
  if !allowed {http.Error(w,"Forbidden host",403);return}
  client:=http.Client{Timeout:14*time.Second,CheckRedirect:func(req *http.Request,via []*http.Request)error{return http.ErrUseLastResponse}}
  req,e:=http.NewRequestWithContext(r.Context(),"GET",u.String(),nil);if e!=nil{http.Error(w,"Invalid request",400);return}
  req.Header.Set("User-Agent","MoyBudget/5.2 (+https://github.com/deniskulikovgpt-creator/alistek)")
  req.Header.Set("Accept","application/json")
  resp,e:=client.Do(req);if e!=nil{http.Error(w,"Map service unavailable",502);return};defer resp.Body.Close()
  if resp.StatusCode<200||resp.StatusCode>=300{http.Error(w,"Remote service unavailable",resp.StatusCode);return}
  body,e:=io.ReadAll(io.LimitReader(resp.Body,8*1024*1024+1));if e!=nil||len(body)>8*1024*1024{http.Error(w,"Response too large",502);return}
  w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");w.Write(body)
 })
 handler:=http.FileServer(http.FS(files))
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
  if r.Host!=address {http.Error(w,"Invalid host",http.StatusForbidden);return}
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Cache-Control","no-cache")
  handler.ServeHTTP(w,r)
 })
 s:=&http.Server{Handler:mux,ReadHeaderTimeout:5*time.Second}
 fmt.Println("Moy Budget 5.2:",home," - keep this window open.")
 go func(){if err:=open();err!=nil{fmt.Println("Open in your browser:",home)}}()
 if err:=s.Serve(l);err!=nil{fmt.Println(err);fmt.Scanln()}
}
