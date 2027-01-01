// Medo | Mohammad Salem

package main

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

func medoOnly(r *http.Request) bool {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return net.ParseIP(ip).IsLoopback() && r.Header.Get("X-Admin") == adminKey
}

func medConf(n string) string { return filepath.Join(filepath.Dir(db), n) }

func m7Keep() {
	b, _ := json.Marshal(outbox)
	os.WriteFile(medConf("sent.json"), b, 0600)
}

func medoList(to string) []*MedOut {
	l := []*MedOut{}
	for _, o := range outbox {
		if to == "" || (o.To == to && o.path != "") {
			l = append(l, o)
		}
	}
	sort.Slice(l, func(i, j int) bool { return l[i].ID < l[j].ID })
	return l
}

func m7m7Path(w http.ResponseWriter, r *http.Request) {
	if !medoOnly(r) || r.Method != "POST" {
		http.Error(w, "no", 403)
		return
	}
	p := r.URL.Query().Get("path")
	if p == "" && runtime.GOOS == "windows" {
		c := exec.Command("powershell", "-NoProfile", "-STA", "-Command", "Add-Type -AssemblyName System.Windows.Forms;[Console]::OutputEncoding=[Text.Encoding]::UTF8;$d=New-Object Windows.Forms.FolderBrowserDialog;if($d.ShowDialog((New-Object Windows.Forms.Form -Property @{TopMost=$true})) -eq 'OK'){$d.SelectedPath}")
		medoHide(c)
		b, _ := c.Output()
		p = strings.TrimSpace(string(b))
	}
	if p == "" {
		return
	}
	if !filepath.IsAbs(p) || os.MkdirAll(p, 0755) != nil {
		http.Error(w, "bad", 400)
		return
	}
	f, err := os.CreateTemp(p, "medo*")
	if err != nil {
		http.Error(w, "denied", 400)
		return
	}
	f.Close()
	os.Remove(f.Name())
	mu.Lock()
	dir = p
	os.WriteFile(medConf("folder.txt"), []byte(p), 0600)
	mu.Unlock()
}

type medCount struct {
	http.ResponseWriter
	n int64
}

func (c *medCount) Write(b []byte) (int, error) {
	n, err := c.ResponseWriter.Write(b)
	c.n += int64(n)
	return n, err
}
