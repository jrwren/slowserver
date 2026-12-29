package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/net/http/httpguts"
	xnws "golang.org/x/net/websocket"

	"github.com/jrwren/slowserver/internal/res"
)

func addHeader(headers http.Header, arg string) error {
	name, value, ok := strings.Cut(arg, ":")
	if !ok || !httpguts.ValidHeaderFieldName(name) || !httpguts.ValidHeaderFieldValue(value) {
		return fmt.Errorf("expected a valid HTTP header in Name: value format")
	}
	headers.Add(name, strings.Trim(value, " \t"))
	return nil
}

func newXNWSConfig(url string, headers http.Header) (*xnws.Config, error) {
	origin := headers.Get("Origin")
	if origin == "" {
		origin = strings.Replace(url, "ws:", "http:", 1)
		origin = strings.Replace(origin, "wss:", "https:", 1)
	}
	config, err := xnws.NewConfig(url, origin)
	if err != nil {
		return nil, err
	}
	// x/net writes Origin from the config separately from the other headers.
	config.Header = headers.Clone()
	config.Header.Del("Origin")
	return config, nil
}

func main() {
	var resolve string
	var k, b, useXNWS bool
	var connectTimeout time.Duration
	headers := make(http.Header)
	flag.Func("H", "Add an HTTP header to the WebSocket handshake (Name: value). May be repeated.", func(arg string) error {
		return addHeader(headers, arg)
	})
	flag.DurationVar(&connectTimeout, "connect-timeout", 5*time.Second,
		"Connect (websocket handshake) timeout.")
	flag.StringVar(&resolve, "resolve", "", "<host:port:addr[,addr]...> Use custom addr to override DNS.")
	flag.BoolVar(&useXNWS, "useXNWS", false, "Use golang.org/x/net/websocket for raw socket instead of data framing as defined in RFC6455.")
	flag.BoolVar(&k, "k", false, "Allow insecure connections when using TLS.")
	flag.BoolVar(&b, "b", false, "Use binary messages.")
	flag.Parse()
	url := flag.Arg(0)

	if useXNWS && resolve != "" {
		fmt.Printf("resolve and useXNWS are mutually exclusive options")
		flag.PrintDefaults()
		return
	}

	if useXNWS {
		config, err := newXNWSConfig(url, headers)
		if err != nil {
			log.Fatal(err)
		}
		ws, err := xnws.DialConfig(config)
		if err != nil {
			log.Fatal(err)
		}
		go io.Copy(ws, os.Stdin)
		io.Copy(os.Stdout, ws)
		return
	}
	dila := &websocket.Dialer{
		Proxy:            http.ProxyFromEnvironment,
		HandshakeTimeout: connectTimeout,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: k,
		},
	}

	if resolve != "" {
		r := strings.Split(resolve, ":")
		host := r[0]
		// port := r[1]
		addrs := r[2:]
		ao := &res.Override{H: host, Addrs: addrs}
		dila.NetDialContext = ao.DialContext
	}
	ws, resp, err := dila.Dial(url, headers)
	if err != nil {
		log.Println("fatal error dialing websocket ", err)
		if err == websocket.ErrBadHandshake {
			log.Printf("%v %v %v\n", resp.StatusCode, resp.Status, resp.Header)
			io.Copy(os.Stderr, resp.Body)
		}
		return
	}
	mt := websocket.TextMessage
	if b {
		mt = websocket.BinaryMessage
	}
	go func() {
		w, err := ws.NextWriter(mt)
		if err != nil {
			log.Fatal("fatal error getting writer:", err)
		}
		io.Copy(w, os.Stdin)
	}()
	for {
		_, r, err := ws.NextReader()
		if err != nil {
			log.Fatal("fatal error getting reader:", err)
		}
		io.Copy(os.Stdout, r)

	}
}
