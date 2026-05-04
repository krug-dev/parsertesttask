package proxy

import (
	"fmt"
	"math/rand"
	"time"
)

type ProxyManager struct {
	proxies []string
	index   int
}

func NewProxyManager(proxies []string) *ProxyManager {
	if len(proxies) == 0 {
		return &ProxyManager{
			proxies: []string{},
			index:   0,
		}
	}
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(proxies), func(i, j int) {
		proxies[i], proxies[j] = proxies[j], proxies[i]
	})
	return &ProxyManager{
		proxies: proxies,
		index:   0,
	}
}

func (p *ProxyManager) GetProxy() string {
	if len(p.proxies) == 0 {
		return ""
	}
	proxy := p.proxies[p.index]
	p.index = (p.index + 1) % len(p.proxies)
	return proxy
}

func (p *ProxyManager) FormatProxy(proxy string) string {
	if proxy == "" {
		return ""
	}
	return fmt.Sprintf("http://%s", proxy)
}