// bell is bundled in the macOS app. It serves one night, and exits with its owner.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"seventhbell/internal/party"
	"syscall"
	"time"
)

func main() {
	var o party.Options
	flag.StringVar(&o.Path, "db", "", "new or existing night.sqlite file")
	flag.StringVar(&o.Mode, "mode", "demo", "demo or night")
	flag.BoolVar(&o.Shared, "table", false, "play on a single Mac")
	flag.BoolVar(&o.Resume, "resume", false, "reopen existing night")
	flag.IntVar(&o.Port, "port", 0, "TCP port")
	ready := flag.String("ready", "", "private launch status file")
	owner := flag.Int("owner", 0, "launcher pid")
	replay := flag.Bool("replay", false, "verify a completed test run locally")
	flag.Parse()
	if o.Path == "" {
		flag.Usage()
		os.Exit(2)
	}
	if *replay {
		if err := party.VerifyReplay(o.Path); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("replay OK")
		return
	}
	syscall.Umask(0077)
	s, info, e := party.Listen(o)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		if *ready != "" {
			os.WriteFile(*ready, []byte(`{"error":"Не удалось открыть ночь. Проверьте сохранение и доступ к папке игры."}`), 0600)
		}
		os.Exit(1)
	}
	defer s.Close()
	if *ready != "" {
		os.MkdirAll(filepath.Dir(*ready), 0700)
		b, _ := json.Marshal(info)
		if os.WriteFile(*ready+".tmp", b, 0600) != nil || os.Rename(*ready+".tmp", *ready) != nil {
			return
		}
		defer os.Remove(*ready)
	} else {
		fmt.Printf("%s:%d  Код %s\n", info.Host, info.Port, info.Code)
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	for {
		select {
		case <-stop:
			return
		case <-time.After(time.Second * 2):
			if *owner > 0 && syscall.Kill(*owner, 0) == syscall.ESRCH {
				return
			}
			if *ready != "" {
				if _, err := os.Stat(*ready + ".stop"); err == nil {
					os.Remove(*ready + ".stop")
					return
				}
			}
		}
	}
}
