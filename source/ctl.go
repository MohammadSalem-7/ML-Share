// Medo | Mohammad Salem

package main

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

const (
	medoVer  = "0.7"
	medoRepo = "mohammadsalem-7/ML-Share"
	medoRule = "name=MLShare-Block"
	medoWAN  = "1.0.0.0-9.255.255.255,11.0.0.0-126.255.255.255,128.0.0.0-169.253.255.255,169.255.0.0-172.15.255.255,172.32.0.0-192.167.255.255,192.169.0.0-223.255.255.255,2000::/3"
)

var msOff, msBlocked atomic.Bool

func m7m7Run(name string, a ...string) error {
	c := exec.Command(name, a...)
	medoHide(c)
	return c.Run()
}

func m7m7Check() {
	msBlocked.Store(m7m7Run("netsh", "advfirewall", "firewall", "show", "rule", medoRule) == nil)
}

func medoBlock(on bool) {
	args := "advfirewall firewall delete rule " + medoRule
	if on {
		exe, _ := os.Executable()
		args = "advfirewall firewall add rule " + medoRule + ` dir=out action=block program="` + exe + `" remoteip=` + medoWAN
	}
	m7m7Run("powershell", "-NoProfile", "-Command", "Start-Process netsh -Verb RunAs -Wait -WindowStyle Hidden -ArgumentList '"+strings.ReplaceAll(args, "'", "''")+"'")
	m7m7Check()
}

func medoNewer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(x) || i < len(y); i++ {
		var n, m int
		if i < len(x) {
			n, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			m, _ = strconv.Atoi(y[i])
		}
		if n != m {
			return n > m
		}
	}
	return false
}

func medoUpdate() (msg, link string) {
	c := http.Client{Timeout: 8 * time.Second}
	r, err := c.Get("https://api.github.com/repos/" + medoRepo + "/releases/latest")
	if err != nil {
		return "مقدرتش أوصل لـ GitHub. اتأكد من النت، أو ألغي حظر الإنترنت", ""
	}
	defer r.Body.Close()
	var v struct {
		Tag string `json:"tag_name"`
		URL string `json:"html_url"`
	}
	if r.StatusCode != 200 || json.NewDecoder(r.Body).Decode(&v) != nil || v.Tag == "" {
		return "مفيش إصدار منشور على GitHub لسه", ""
	}
	if medoNewer(strings.TrimPrefix(v.Tag, "v"), medoVer) && strings.HasPrefix(v.URL, "https://github.com/") {
		return "فيه إصدار جديد " + v.Tag, v.URL
	}
	return "عندك آخر إصدار (" + medoVer + ")", ""
}

func medoCtl(w http.ResponseWriter, r *http.Request) {
	if !medoOnly(r) || r.Method != "POST" {
		http.Error(w, "no", 403)
		return
	}
	msg, link := "", ""
	switch r.URL.Query().Get("do") {
	case "stop":
		msOff.Store(true)
		msg = "السيرفر وقف، الأجهزة التانية مش هتقدر توصل"
	case "start":
		msOff.Store(false)
		msg = "السيرفر اشتغل"
	case "block", "unblock":
		want := r.URL.Query().Get("do") == "block"
		medoBlock(want)
		if msBlocked.Load() != want {
			msg = "ماتغيرش حاجة. لازم توافق على رسالة Windows"
		} else if !want {
			msg = "اتلغى حظر الإنترنت"
		} else if c, err := net.DialTimeout("tcp", "1.1.1.1:443", 3*time.Second); err == nil {
			c.Close()
			msg = "تحذير: القاعدة اتضافت بس البرنامج لسه بيوصل للنت. اتأكد إن Windows Firewall شغال"
		} else {
			msg = "اتأكدت: البرنامج مش قادر يوصل للنت"
		}
	case "name":
		m7m7Name(r.URL.Query().Get("n"))
	case "clear":
		medoWipe()
		msg = "السجل اتمسح، وملفاتك زي ما هي"
	case "update":
		msg, link = medoSeek()
	case "exit":
		mu.Lock()
		medoSave()
		time.AfterFunc(500*time.Millisecond, func() { os.Exit(0) })
		msg = "البرنامج اتقفل. تقدر تقفل الصفحة"
		defer mu.Unlock()
	}
	medoSay(w, map[string]string{"msg": msg, "link": link})
}
