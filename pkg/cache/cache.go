package cache

import "time"

type Cache struct {
	data map[string]string
}

func New() *Cache {
	return &Cache{}
}

func (c *Cache) Set(key, value string, ttl time.Duration) {
	c.data[key] = value
}

func (c *Cache) Get(key string) string {
	return c.data[key]
}
