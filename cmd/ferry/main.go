package main

import (
	"flag"
	"log"
	"os"
	"strings"

	"github.com/zhanbo0523/ferry/internal/device"
	"github.com/zhanbo0523/ferry/internal/httpserver"
	"github.com/zhanbo0523/ferry/internal/share"
	"github.com/zhanbo0523/ferry/internal/store"
	"github.com/zhanbo0523/ferry/internal/transfer"
	"github.com/zhanbo0523/ferry/web"
)

func main() {
	addr := flag.String("addr", "0.0.0.0:8787", "listen address")
	flag.Parse()

	st, err := store.Open()
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer st.Close()

	frontend, err := web.Dist()
	if err != nil {
		log.Fatalf("load embedded frontend: %v", err)
	}

	srv := httpserver.New(httpserver.Config{
		Addr:     *addr,
		Store:    st,
		Devices:  device.New(st),
		Share:    share.New(st),
		Transfer: transfer.New(st),
		Frontend: frontend,
	})

	log.Printf("Ferry listening on %s", *addr)
	log.Printf("Open http://127.0.0.1%s on this computer to manage the share", portPart(*addr))
	if err := srv.ListenAndServe(); err != nil {
		log.Printf("server exited: %v", err)
		os.Exit(1)
	}
}

func portPart(addr string) string {
	if i := strings.LastIndex(addr, ":"); i >= 0 {
		return addr[i:]
	}
	return ":8787"
}
