package launcher

import (
	"net/url"
	"os"
	"os/exec"
	"testing"

	"github.com/runZeroInc/go-rod/lib/defaults"
	"github.com/runZeroInc/go-rod/lib/launcher/flags"
	"github.com/runZeroInc/go-rod/lib/utils"
	"github.com/runZeroInc/go-rod/pkg/got"
)

var setup = got.Setup(nil)

func TestToHTTP(t *testing.T) {
	g := setup(t)

	u, _ := url.Parse("wss://a.com")
	g.Eq("https", toHTTP(*u).Scheme)

	u, _ = url.Parse("ws://a.com")
	g.Eq("http", toHTTP(*u).Scheme)
}

func TestToWS(t *testing.T) {
	g := setup(t)

	u, _ := url.Parse("https://a.com")
	g.Eq("wss", toWS(*u).Scheme)

	u, _ = url.Parse("http://a.com")
	g.Eq("ws", toWS(*u).Scheme)
}

func TestLaunchOptions(t *testing.T) {
	g := setup(t)

	defaults.Show = true
	defaults.Devtools = true
	inContainer = true

	// restore
	defer func() {
		defaults.ResetWith("")
		inContainer = utils.InContainer
	}()

	l := NewMust()

	g.False(l.Has(flags.Headless))

	g.True(l.Has(flags.NoSandbox))

	g.True(l.Has("auto-open-devtools-for-tabs"))
}

func TestProxyExecFlags(t *testing.T) {
	g := setup(t)
	defer defaults.ResetWith("")

	get := func(conf *Browser, f flags.Flag) ([]string, bool) {
		v, ok := GetExecFlags(conf)[f]
		return v, ok
	}

	defaults.Proxy = "127.0.0.1:1"
	v, _ := get(&Browser{}, flags.ProxyServer)
	g.Eq([]string{"127.0.0.1:1"}, v)

	conf := &Browser{Proxy: "127.0.0.1:2"}
	v, _ = get(conf, flags.ProxyServer)
	g.Eq([]string{"127.0.0.1:2"}, v)

	conf.WithExecFlags = map[string]string{"proxy-server": "127.0.0.1:3"}
	v, _ = get(conf, flags.ProxyServer)
	g.Eq([]string{"127.0.0.1:3"}, v)

	conf = &Browser{
		Proxy:            "127.0.0.1:2",
		ProxyBypassList:  "example.com",
		WithoutExecFlags: []string{"proxy-server", "proxy-bypass-list"},
	}
	_, ok := get(conf, flags.ProxyServer)
	g.False(ok)
	_, ok = get(conf, flags.ProxyBypassList)
	g.False(ok)

	conf = &Browser{ProxyBypassList: "example.com;*.test", ProxyLoopback: true}
	v, _ = get(conf, flags.ProxyBypassList)
	g.Eq([]string{"<-loopback>;example.com;*.test"}, v)

	v, _ = get(&Browser{ProxyLoopback: true}, flags.ProxyBypassList)
	g.Eq([]string{"<-loopback>"}, v)

	defaults.Proxy = ""
	_, ok = get(&Browser{}, flags.ProxyServer)
	g.False(ok)
	_, ok = get(&Browser{}, flags.ProxyBypassList)
	g.False(ok)
}

func TestTestOpen(_ *testing.T) {
	openExec = func(_ string, _ ...string) *exec.Cmd {
		cmd := exec.Command("not-exists")
		cmd.Process = &os.Process{}
		return cmd
	}
	defer func() { openExec = exec.Command }()

	Open("about:blank")
}
