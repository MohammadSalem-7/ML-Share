// Medo | Mohammad Salem

package main

import (
	"os"
	"strings"
	"sync/atomic"
)

var msNick, msNew atomic.Value

func msHostName() string {
	if s, _ := msNick.Load().(string); s != "" {
		return s
	}
	s, _ := os.Hostname()
	return s
}

func m7m7Name(n string) {
	n = strings.TrimSpace(n)
	if n != "" && len(n) <= 80 {
		msNick.Store(n)
		os.WriteFile(medConf("name.txt"), []byte(n), 0600)
	}
}

func m7m7Start() {
	if b, err := os.ReadFile(medConf("name.txt")); err == nil {
		msNick.Store(string(b))
	}
	go medoSeek()
}

func medoSeek() (string, string) {
	msg, link := medoUpdate()
	if link != "" {
		msNew.Store([]string{msg, link})
	}
	return msg, link
}

func medoWipe() {
	mu.Lock()
	defer mu.Unlock()
	for k, t := range all {
		if t.State == "done" || t.State == "rejected" {
			delete(all, k)
		}
	}
	for k, o := range outbox {
		if o.State == "done" || o.State == "rejected" {
			os.Remove(o.path)
			delete(outbox, k)
		}
	}
	medoSave()
	m7Keep()
}
