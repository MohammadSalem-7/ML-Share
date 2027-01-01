// Medo | Mohammad Salem

package main

import (
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
)

//go:embed index.html
var page []byte

//go:embed fonts logo.svg qr.js
var assets embed.FS

const chunkMax = 4 << 20

type M7m7File struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	Got  int64  `json:"got"`
}
type MedoMove struct {
	ID, Token, Sender, IP, State, Saved, Dir string
	Files                                    []*M7m7File
}

var (
	mu       sync.Mutex
	all      = map[string]*MedoMove{}
	dir, db  string
	adminKey = medoRand()
	reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\..*)?$`)
)

func medoRand() string { b := make([]byte, 16); rand.Read(b); return hex.EncodeToString(b) }

func msSafe(p string) bool {
	for _, s := range strings.Split(p, "/") {
		if s == "" || strings.EqualFold(s, ".partial") || strings.ContainsAny(s, `\:*?"<>|`) || strings.HasSuffix(s, ".") || strings.HasSuffix(s, " ") || reserved.MatchString(s) {
			return false
		}
		for _, r := range s {
			if r < 32 {
				return false
			}
		}
	}
	return len(p) < 1024
}

func medoSave() {
	b, _ := json.Marshal(all)
	if os.WriteFile(db+".tmp", b, 0600) == nil {
		os.Rename(db+".tmp", db)
	}
}
func medPart(t *MedoMove, i int) string { return filepath.Join(t.Dir, ".partial", t.ID, fmt.Sprint(i)) }
func medoSay(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if t, ok := v.(*MedoMove); ok {
		c := *t
		c.Dir, c.Saved = "", ""
		v = c
	}
	json.NewEncoder(w).Encode(v)
}

func m7Done(t *MedoMove) error {
	for _, f := range t.Files {
		if f.Got != f.Size {
			return nil
		}
	}
	for i, f := range t.Files {
		dst := filepath.Join(t.Dir, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		dst = msName(dst)
		if f.Size == 0 {
			if err := os.WriteFile(dst, nil, 0644); err != nil {
				return err
			}
		} else if err := os.Rename(medPart(t, i), dst); err != nil {
			return err
		}
	}
	os.RemoveAll(filepath.Join(t.Dir, ".partial", t.ID))
	t.State, t.Saved = "done", t.Dir
	return nil
}

func medoAsk(w http.ResponseWriter, r *http.Request) {
	var in MedoMove
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&in) != nil || len(in.Files) == 0 || len(in.Files) > 5000 || len(in.Sender) > 80 {
		http.Error(w, "bad", 400)
		return
	}
	seen := map[string]bool{}
	for _, f := range in.Files {
		k := ""
		if f != nil {
			k = strings.ToLower(f.Path)
		}
		if f == nil || !msSafe(f.Path) || f.Size < 0 || seen[k] {
			http.Error(w, "bad file", 400)
			return
		}
		seen[k], f.Got = true, 0
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	mu.Lock()
	defer mu.Unlock()
	n := 0
	for _, t := range all {
		if t.State == "waiting" {
			n++
		}
	}
	if n >= 20 {
		http.Error(w, "busy", 429)
		return
	}
	t := &MedoMove{ID: medoRand(), Token: medoRand(), Sender: in.Sender, IP: ip, State: "waiting", Files: in.Files}
	all[t.ID] = t
	medoSave()
	medoSay(w, t)
}

func msWho(r *http.Request) *MedoMove {
	t := all[r.URL.Query().Get("id")]
	if t == nil || r.Header.Get("X-Token") != t.Token {
		return nil
	}
	return t
}

func medState(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	if t := msWho(r); t != nil {
		medoSay(w, t)
	} else {
		http.Error(w, "no", 403)
	}
}

func m7m7Bit(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	t := msWho(r)
	ok := t != nil && t.State == "accepted"
	mu.Unlock()
	if !ok {
		io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, chunkMax))
		http.Error(w, "not approved", 403)
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, chunkMax))
	sum := sha256.Sum256(b)
	if err != nil || hex.EncodeToString(sum[:]) != r.Header.Get("X-SHA256") {
		http.Error(w, "corrupt", 422)
		return
	}
	var i int
	var off int64
	fmt.Sscan(r.URL.Query().Get("file"), &i)
	fmt.Sscan(r.URL.Query().Get("offset"), &off)
	mu.Lock()
	defer mu.Unlock()
	if t.State != "accepted" || i < 0 || i >= len(t.Files) || off != t.Files[i].Got || off+int64(len(b)) > t.Files[i].Size {
		http.Error(w, "conflict", 409)
		return
	}
	os.MkdirAll(filepath.Dir(medPart(t, i)), 0755)
	f, err := os.OpenFile(medPart(t, i), os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		_, err = f.WriteAt(b, off)
		if err == nil {
			err = f.Sync()
		}
		f.Close()
	}
	if err == nil {
		t.Files[i].Got += int64(len(b))
		err = m7Done(t)
		medoSave()
	}
	if err != nil {
		log.Print(err)
		http.Error(w, "disk", 500)
		return
	}
	medoSay(w, t)
}

func medoBoss(w http.ResponseWriter, r *http.Request) {
	if !medoOnly(r) {
		http.Error(w, "no", 403)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if r.Method == "POST" {
		t, a := all[r.FormValue("id")], r.FormValue("action")
		if t != nil && t.State == "waiting" && a == "accept" {
			t.State, t.Dir = "accepted", dir
			m7Done(t)
		} else if t != nil && t.State != "done" && a == "reject" {
			t.State = "rejected"
			os.RemoveAll(filepath.Join(t.Dir, ".partial", t.ID))
		}
		medoSave()
	}
	list := []MedoMove{}
	for _, t := range all {
		c := *t
		c.Token = ""
		list = append(list, c)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	medoSay(w, map[string]any{"dir": dir, "urls": msLinks(flag.Lookup("port").Value.String()), "list": list, "out": medoList(""), "off": msOff.Load(), "blocked": msBlocked.Load(), "name": msHostName(), "update": msNew.Load(), "peers": msLive(peers), "found": msLive(found), "port": flag.Lookup("port").Value.String()})
}

func msLinks(port string) (out []string) {
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
			out = append(out, "http://"+net.JoinHostPort(n.IP.String(), port))
		}
	}
	return
}

func medoShield(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.Host)
		ip := net.ParseIP(host)
		from, _, _ := net.SplitHostPort(r.RemoteAddr)
		src := net.ParseIP(from)
		o := r.Header.Get("Origin")
		if msOff.Load() && !src.IsLoopback() {
			http.Error(w, "stopped", 503)
			return
		}
		if (host != "localhost" && ip == nil) || (o != "" && o != "http://"+r.Host) || !(src.IsPrivate() || src.IsLoopback() || src.IsLinkLocalUnicast()) {
			http.Error(w, "forbidden", 403)
			return
		}
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		h.ServeHTTP(w, r)
	})
}

func main() {
	home, _ := os.UserHomeDir()
	port := flag.String("port", "47800", "")
	flag.StringVar(&dir, "dir", filepath.Join(home, "Downloads"), "")
	open := flag.Bool("open", true, "")
	key := flag.String("key", "", "admin key (tests only)")
	flag.StringVar(&db, "db", "", "")
	flag.Parse()
	conf, _ := os.UserConfigDir()
	conf = filepath.Join(conf, "M L.Share")
	os.MkdirAll(conf, 0700)
	if f, err := os.OpenFile(filepath.Join(conf, "medo.log"), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600); err == nil {
		log.SetOutput(f)
	}
	if b, err := os.ReadFile(filepath.Join(conf, "admin.key")); err == nil && len(b) == 32 {
		adminKey = string(b)
	} else {
		os.WriteFile(filepath.Join(conf, "admin.key"), []byte(adminKey), 0600)
	}
	if *key != "" {
		adminKey = *key
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatal(err)
	}
	if db == "" {
		conf, _ := os.UserConfigDir()
		os.MkdirAll(filepath.Join(conf, "M L.Share"), 0700)
		db = filepath.Join(conf, "M L.Share", "history.json")
	}
	if b, err := os.ReadFile(db); err == nil && json.Unmarshal(b, &all) != nil {
		os.Rename(db, db+".corrupt")
		all = map[string]*MedoMove{}
	}
	set := false
	flag.Visit(func(f *flag.Flag) { set = set || f.Name == "dir" })
	if b, err := os.ReadFile(medConf("folder.txt")); err == nil && !set && os.MkdirAll(string(b), 0755) == nil {
		dir = string(b)
	}
	for _, t := range all {
		if t.Dir == "" {
			t.Dir = dir
		}
	}
	if b, err := os.ReadFile(medConf("sent.json")); err == nil {
		json.Unmarshal(b, &outbox)
	}
	for _, o := range outbox {
		if o.State != "done" {
			o.State = "rejected"
		}
	}
	m := http.NewServeMux()
	m.HandleFunc("/api/ctl", medoCtl)
	m.HandleFunc("/api/folder", m7m7Path)
	m.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	m.Handle("GET /fonts/", http.FileServerFS(assets))
	m.Handle("GET /logo.svg", http.FileServerFS(assets))
	m.HandleFunc("POST /api/offer", medoAsk)
	m.HandleFunc("GET /api/status", medState)
	m.HandleFunc("PUT /api/chunk", m7m7Bit)
	m.HandleFunc("/api/admin", medoBoss)
	m.HandleFunc("GET /api/me", medoMe)
	m.HandleFunc("POST /api/send", medoPush)
	m.HandleFunc("/api/get", m7Pull)
	m.Handle("GET /qr.js", http.FileServerFS(assets))
	l, err := net.Listen("tcp", ":"+*port)
	if err != nil {
		if *open && runtime.GOOS == "windows" {
			exec.Command("rundll32", "url.dll,FileProtocolHandler", "http://localhost:"+*port+"/#"+adminKey).Start()
		}
		log.Fatal(err)
	}
	os.RemoveAll(filepath.Join(dir, ".partial", "out"))
	go m7m7Find(*port)
	local := "http://localhost:" + *port + "/#" + adminKey
	fmt.Println("M L.Share:", local, "\nDevices:", msLinks(*port))
	if *open && runtime.GOOS == "windows" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", local).Start()
	}
	m7m7Check()
	m7m7Start()
	log.Fatal(http.Serve(l, medoShield(m)))
}

func msName(p string) string {
	ext := filepath.Ext(p)
	q := p
	for i := 1; ; i++ {
		if _, err := os.Lstat(q); os.IsNotExist(err) {
			return q
		}
		q = fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(p, ext), i, ext)
	}
}
