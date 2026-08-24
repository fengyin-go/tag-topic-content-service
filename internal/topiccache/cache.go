package topiccache

type Topic struct { Title, Slug, State string }
type Cache struct { topics map[string]*Topic }
func New() *Cache { return &Cache{topics: make(map[string]*Topic)} }
func (c *Cache) Begin(key string) *Topic { t := &Topic{}; c.topics[key] = t; return t }
func (c *Cache) Get(key string) (*Topic, bool) { t, ok := c.topics[key]; return t, ok }
func (c *Cache) Remove(key string)             { delete(c.topics, key) }
