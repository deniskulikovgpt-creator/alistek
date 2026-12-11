package main

import (
 "embed"
 "fmt"
 "io/fs"
 "net"
 "net/http"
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
  if e==nil { r.Body.Close(); if r.Header.Get("X-Moy-Budget")=="5.0" { _=open(); return } }
  fmt.Println("Port 18736 is busy. Close the previous Moy Budget window and its console, then restart.");fmt.Scanln();return
 }
 mux:=http.NewServeMux()
 mux.HandleFunc("/__budget_status",func(w http.ResponseWriter,r *http.Request){w.Header().Set("X-Moy-Budget","5.0");w.WriteHeader(http.StatusNoContent)})
 handler:=http.FileServer(http.FS(files))
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
  if r.Host!=address {http.Error(w,"Invalid host",http.StatusForbidden);return}
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("Cache-Control","no-cache")
  handler.ServeHTTP(w,r)
 })
 s:=&http.Server{Handler:mux,ReadHeaderTimeout:5*time.Second}
 fmt.Println("Moy Budget 5.0:",home," - keep this window open.")
 go func(){if err:=open();err!=nil{fmt.Println("Open in your browser:",home)}}()
 if err:=s.Serve(l);err!=nil{fmt.Println(err);fmt.Scanln()}
}
