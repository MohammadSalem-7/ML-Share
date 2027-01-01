// Medo | Mohammad Salem

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type M7m7Dev struct {
	ID, Name, IP string
	seen         time.Time
}
type MedOut struct {
	ID, To, Name, Dev, From, State, path string
	Size                                 int64
}

var (
	peers, found = map[string]*M7m7Dev{}, map[string]*M7m7Dev{}
	outbox       = map[string]*MedOut{}
	instance     = medoRand()
)

func m7m7Find(port string) {
	c, err := net.ListenPacket("udp4", ":47800")
	if err != nil {
		return
	}
	go func() {
		for ; ; time.Sleep(3 * time.Second) {
			to := []net.IP{net.IPv4bcast}
			addrs, _ := net.InterfaceAddrs()
			for _, a := range addrs {
				if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
					b := net.IP(make([]byte, 4))
					for i := range b {
						b[i] = n.IP.To4()[i] | ^n.Mask[len(n.Mask)-4+i]
					}
					to = append(to, b)
				}
			}
			for _, ip := range to {
				if msOff.Load() {
					break
				}
				c.WriteTo([]byte("MLSHARE1|"+instance+"|"+port+"|"+msHostName()), &net.UDPAddr{IP: ip, Port: 47800})
			}
		}
	}()
	b := make([]byte, 300)
	for {
		n, a, err := c.ReadFrom(b)
		if err != nil {
			return
		}
		s := strings.SplitN(string(b[:n]), "|", 4)
		ip := a.(*net.UDPAddr).IP
		if len(s) == 4 && s[0] == "MLSHARE1" && s[1] != instance && len(s[1]) == 32 && (ip.IsPrivate() || ip.IsLoopback()) && s[2] == port {
			mu.Lock()
			if len(found) < 50 {
				found[s[1]] = &M7m7Dev{s[1], s[3], ip.String(), time.Now()}
			}
			mu.Unlock()
		}
	}
}

func msLive(m map[string]*M7m7Dev) []*M7m7Dev {
	l := []*M7m7Dev{}
	for k, p := range m {
		if time.Since(p.seen) > 10*time.Second {
			delete(m, k)
		} else {
			l = append(l, p)
		}
	}
	sort.Slice(l, func(i, j int) bool { return l[i].ID < l[j].ID })
	return l
}

func medHide(secret string) string {
	s := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(s[:8])
}

func medoMe(w http.ResponseWriter, r *http.Request) {
	secret, name := r.Header.Get("X-Device"), r.URL.Query().Get("name")
	if len(secret) != 32 || len(name) > 80 {
		http.Error(w, "bad", 400)
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	mu.Lock()
	defer mu.Unlock()
	id := medHide(secret)
	if peers[id] != nil || len(peers) < 50 {
		peers[id] = &M7m7Dev{id, name, ip, time.Now()}
	}
	others := []*M7m7Dev{}
	for _, p := range msLive(peers) {
		if p.ID != id {
			others = append(others, p)
		}
	}
	medoSay(w, map[string]any{"offers": medoList(id), "phones": others, "pcs": msLive(found), "host": msHostName(), "port": flag.Lookup("port").Value.String()})
}

func medoPush(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	name := q.Get("name")
	from := ""
	if !medoOnly(r) {
		mu.Lock()
		p, n := peers[medHide(r.Header.Get("X-Device"))], 0
		for _, o := range outbox {
			if o.From != "" && o.State == "waiting" {
				n++
			}
		}
		ok := p != nil && peers[q.Get("to")] != nil && n < 20
		if ok {
			from = p.Name
		}
		mu.Unlock()
		if !ok {
			http.Error(w, "no", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4<<30)
	}
	if !msSafe(name) || strings.Contains(name, "/") {
		http.Error(w, "no", 403)
		return
	}
	o := &MedOut{ID: medoRand(), To: q.Get("to"), Name: name, From: from}
	o.path = filepath.Join(dir, ".partial", "out", o.ID)
	os.MkdirAll(filepath.Dir(o.path), 0755)
	f, err := os.Create(o.path)
	if err == nil {
		o.Size, err = io.Copy(f, r.Body)
		f.Close()
	}
	if err != nil {
		os.Remove(o.path)
		http.Error(w, "disk", 500)
		return
	}
	mu.Lock()
	o.State = "waiting"
	if p := peers[o.To]; p != nil {
		o.Dev = p.Name
	}
	outbox[o.ID] = o
	m7Keep()
	mu.Unlock()
}

func m7Pull(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	o := outbox[r.URL.Query().Get("id")]
	if o != nil && r.Method == "DELETE" {
		o.State = "rejected"
		os.Remove(o.path)
		m7Keep()
	}
	mu.Unlock()
	if o == nil || o.path == "" {
		http.NotFound(w, r)
	} else if r.Method == "GET" {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(o.Name))
		mu.Lock()
		o.State = "downloading"
		mu.Unlock()
		c := &medCount{ResponseWriter: w}
		http.ServeFile(c, r, o.path)
		end := o.Size
		var from, to, all int64
		if _, e := fmt.Sscanf(w.Header().Get("Content-Range"), "bytes %d-%d/%d", &from, &to, &all); e == nil {
			end = to + 1
		}
		if http.NewResponseController(w).Flush() == nil && end == o.Size && c.n == end-from {
			mu.Lock()
			o.State = "done"
			m7Keep()
			mu.Unlock()
		}
	}
}
