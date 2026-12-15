package db

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
)

// 查询结果内存缓存：API / MCP 共用 Store 读路径。写操作后按命名空间 bump 版本并删掉旧条目。
const (
	cacheNSSecurity     = "security"
	cacheNSOrganization = "organization"
	cacheNSDict         = "dict"
	cacheNSGeo          = "geo"
	cacheNSMacro        = "macro"
	cacheNSPerson       = "person"
	cacheNSTheme        = "theme"
	cacheNSIndustry     = "industry"
	cacheNSGraph        = "graph"
	cacheNSWhitelist    = "whitelist"
	cacheNSBlacklist    = "blacklist"
	cacheNSFiling       = "filing"
	cacheNSEarnings     = "earnings"
	cacheNSEarningsCall = "earnings_call"
)

type queryCache struct {
	mu   sync.RWMutex
	ver  map[string]uint64
	data map[string]any
}

func newQueryCache() queryCache {
	return queryCache{
		ver:  make(map[string]uint64),
		data: make(map[string]any),
	}
}

func (c *queryCache) version(ns string) uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ver[ns]
}

func (c *queryCache) get(ns, key string) (any, bool) {
	ver := c.version(ns)
	full := cacheFullKey(ns, ver, key)
	c.mu.RLock()
	v, ok := c.data[full]
	c.mu.RUnlock()
	return v, ok
}

func (c *queryCache) set(ns, key string, val any) {
	ver := c.version(ns)
	full := cacheFullKey(ns, ver, key)
	c.mu.Lock()
	c.data[full] = val
	c.mu.Unlock()
}

func (c *queryCache) invalidate(namespaces ...string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, ns := range namespaces {
		if ns == "" {
			continue
		}
		c.ver[ns]++
		prefix := ns + "/"
		for k := range c.data {
			if len(k) >= len(prefix) && k[:len(prefix)] == prefix {
				delete(c.data, k)
			}
		}
	}
}

func cacheFullKey(ns string, ver uint64, key string) string {
	return fmt.Sprintf("%s/%d/%s", ns, ver, key)
}

func queryCacheKey(parts ...any) string {
	b, err := json.Marshal(parts)
	if err != nil {
		b = []byte(fmt.Sprint(parts...))
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:12])
}

func (s *Store) queryCacheGet(ns, key string) (any, bool) {
	return s.qcache.get(ns, key)
}

func (s *Store) queryCacheSet(ns, key string, val any) {
	s.qcache.set(ns, key, val)
}

func (s *Store) invalidateCache(namespaces ...string) {
	s.qcache.invalidate(namespaces...)
}

func (s *Store) invalidateSecurityCaches() {
	s.invalidateCache(cacheNSSecurity)
}

func (s *Store) invalidateOrganizationCaches() {
	s.invalidateCache(cacheNSOrganization, cacheNSSecurity, cacheNSMacro)
}

func (s *Store) invalidateDictCaches() {
	s.invalidateCache(cacheNSDict, cacheNSMacro, cacheNSSecurity, cacheNSPerson, cacheNSTheme, cacheNSIndustry)
}

func (s *Store) invalidateGeoCaches() {
	s.invalidateCache(cacheNSGeo, cacheNSMacro, cacheNSOrganization)
}

func (s *Store) invalidateMacroCaches() {
	s.invalidateCache(cacheNSMacro)
}

func (s *Store) invalidatePersonCaches() {
	s.invalidateCache(cacheNSPerson)
}

func (s *Store) invalidateThemeCaches() {
	s.invalidateCache(cacheNSTheme)
}

func (s *Store) invalidateIndustryCaches() {
	s.invalidateCache(cacheNSIndustry)
}

func (s *Store) invalidateGraphCaches() {
	s.invalidateCache(cacheNSGraph)
}

func (s *Store) invalidateWhitelistCaches() {
	s.invalidateCache(cacheNSWhitelist, cacheNSSecurity, cacheNSEarnings, cacheNSEarningsCall)
}

func (s *Store) invalidateBlacklistCaches() {
	s.invalidateCache(cacheNSBlacklist, cacheNSSecurity, cacheNSEarnings, cacheNSEarningsCall)
}

func (s *Store) invalidateFilingCaches() {
	s.invalidateCache(cacheNSFiling)
}

func (s *Store) invalidateEarningsCaches() {
	s.invalidateCache(cacheNSEarnings)
}

func (s *Store) invalidateEarningsCallCaches() {
	s.invalidateCache(cacheNSEarningsCall)
}