package outboundgroup

import (
	"runtime"
	"sync"
	"testing"

	C "github.com/metacubex/mihomo/constant"
	P "github.com/metacubex/mihomo/constant/provider"

	"github.com/stretchr/testify/require"
)

type raceProxy struct {
	C.Proxy
	name string
}

func (p *raceProxy) Name() string                { return p.name }
func (p *raceProxy) AliveForTestUrl(string) bool { return true }
func (p *raceProxy) LastDelayForTestUrl(string) uint16 {
	runtime.Gosched() // let another pick run in the middle of this one
	return 100
}

type raceProvider struct {
	P.ProxyProvider
	proxies []C.Proxy
}

func (p *raceProvider) Name() string               { return "race" }
func (p *raceProvider) VehicleType() P.VehicleType { return P.Compatible }
func (p *raceProvider) Proxies() []C.Proxy         { return p.proxies }
func (p *raceProvider) Version() uint32            { return 1 }
func (p *raceProvider) Touch()                     {}
func (p *raceProvider) HealthCheck()               {}

// The API selects a node while connections read the selection. Run with -race.
func TestSelectionIsSafeForConcurrentUse(t *testing.T) {
	provider := &raceProvider{proxies: []C.Proxy{&raceProxy{name: "a"}, &raceProxy{name: "longer name"}}}
	option := GroupCommonOption{Name: "group", URL: testUrl}
	providers := []P.ProxyProvider{provider}
	selector, err := NewSelector(option, SelectorOption{}, provider.proxies[0], providers)
	require.NoError(t, err)
	urlTest, err := NewURLTest(option, URLTestOption{}, provider.proxies[0], providers)
	require.NoError(t, err)

	for name, group := range map[string]interface {
		SelectAble
		Now() string
		MarshalJSON() ([]byte, error)
	}{"select": selector, "url-test": urlTest} {
		t.Run(name, func(t *testing.T) {
			var wg sync.WaitGroup
			run := func(f func()) {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for i := 0; i < 500; i++ {
						f()
					}
				}()
			}
			run(func() { group.ForceSet("a") })
			run(func() { group.ForceSet("longer name") })
			for i := 0; i < 2; i++ {
				run(func() { group.Now() })
				run(func() { _, _ = group.MarshalJSON() })
			}
			wg.Wait()

			require.NoError(t, group.Set("longer name"))
			require.Equal(t, "longer name", group.Now())
		})
	}
}

// A health check resets the shared pick of url-test while connections make it.
func TestURLTestPickIsSafeDuringHealthCheck(t *testing.T) {
	provider := &raceProvider{proxies: []C.Proxy{&raceProxy{name: "a"}, &raceProxy{name: "b"}}}
	urlTest, err := NewURLTest(GroupCommonOption{Name: "group", URL: testUrl}, URLTestOption{}, provider.proxies[0], []P.ProxyProvider{provider})
	require.NoError(t, err)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				urlTest.fast(false)
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 500; i++ {
				urlTest.fastSingle.Reset() // as healthCheck does
			}
		}()
	}
	wg.Wait()
}
