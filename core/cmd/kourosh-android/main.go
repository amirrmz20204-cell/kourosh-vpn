package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"unsafe"

	"kourosh"

	"github.com/xjasonlyu/tun2socks/v2/engine"
)

var (
	mu       sync.Mutex
	logs     []string
	tunOn    bool
	socksPrt = 10808
	httpPrt  = 10809
	curCfg   string
)

func main() {}

func addLog(s string) {
	mu.Lock()
	logs = append(logs, s)
	if len(logs) > 300 {
		logs = logs[len(logs)-300:]
	}
	mu.Unlock()
}

func logsText() string {
	mu.Lock()
	defer mu.Unlock()
	return strings.Join(logs, "\n")
}

// KSearch runs the full «جستجو» pipeline and returns the result JSON.
//
//export KSearch
func KSearch(reqJSON *C.char) *C.char {
	reqStr := C.GoString(reqJSON)
	var req kourosh.SearchRequest
	if err := json.Unmarshal([]byte(reqStr), &req); err != nil {
		out, _ := json.Marshal(map[string]any{"error": err.Error()})
		return C.CString(string(out))
	}
	addLog("جستجو آغاز شد ...")
	res := kourosh.RunSearch(req)
	for _, l := range res.Logs {
		addLog(l)
	}
	if res.Best != nil {
		kourosh.SetDesktopCandidate(res.Best)
		addLog("روش برتر: " + res.Best.Name)
	} else {
		addLog("روش مناسبی پیدا نشد.")
	}
	out, _ := json.Marshal(res)
	return C.CString(string(out))
}

// KConnect starts xray with the stored best config and routes the TUN fd
// through it with tun2socks.
//
//export KConnect
func KConnect(fd C.int, cfgJSON *C.char) *C.char {
	_ = cfgJSON
	mu.Lock()
	defer mu.Unlock()
	if tunOn {
		return C.CString(`{"ok":true,"note":"already connected"}`)
	}
	cfg := kourosh.DesktopConfig()
	if cfg == "" {
		addLog("ابتدا «جستجو» را بزنید.")
		return C.CString(`{"ok":false,"error":"no selected method: run search first"}`)
	}
	socksPrt = 10808
	httpPrt = 10809
	cfgWithPorts, err := kourosh.SetInboundPorts(cfg, socksPrt, httpPrt)
	if err != nil {
		return errJSON(err)
	}
	if err := kourosh.StartXray(cfgWithPorts); err != nil {
		addLog("خطای شروع هسته: " + err.Error())
		return errJSON(err)
	}
	curCfg = cfgWithPorts
	engine.Insert(&engine.Key{
		Device:   fmt.Sprintf("fd://%d", int(fd)),
		Proxy:    fmt.Sprintf("socks5://127.0.0.1:%d", socksPrt),
		MTU:      1500,
		LogLevel: "warning",
	})
	engine.Start()
	tunOn = true
	addLog(fmt.Sprintf("اتصال برقرار شد (TUN fd=%d → SOCKS 127.0.0.1:%d)", int(fd), socksPrt))
	out, _ := json.Marshal(map[string]any{"ok": true, "socks_port": socksPrt, "http_port": httpPrt})
	return C.CString(string(out))
}

// KStop stops the VPN engine and xray.
//
//export KStop
func KStop() C.int {
	mu.Lock()
	defer mu.Unlock()
	if tunOn {
		func() {
			defer func() { _ = recover() }()
			engine.Stop()
		}()
		tunOn = false
	}
	kourosh.StopXray()
	curCfg = ""
	addLog("اتصال قطع شد.")
	return 0
}

// KStatus returns a JSON status object.
//
//export KStatus
func KStatus() *C.char {
	mu.Lock()
	on := tunOn
	mu.Unlock()
	out, _ := json.Marshal(map[string]any{
		"connected":  on,
		"running":    kourosh.Running(),
		"socks_port": socksPrt,
		"http_port":  httpPrt,
	})
	return C.CString(string(out))
}

// KLogs returns the log lines.
//
//export KLogs
func KLogs() *C.char {
	return C.CString(logsText())
}

// KFree frees a C string returned by the functions above.
//
//export KFree
func KFree(p unsafe.Pointer) {
	C.free(p)
}

func errJSON(err error) *C.char {
	out, _ := json.Marshal(map[string]any{"ok": false, "error": err.Error()})
	return C.CString(string(out))
}
