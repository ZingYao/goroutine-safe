package counter

import "sync"

type Counter struct {
	num    int64
	locker *sync.Mutex
}

func NewCounter() *Counter {
	return &Counter{
		num:    0,
		locker: new(sync.Mutex),
	}
}

func (c *Counter) Incr() (*Counter, int64) {
	c.locker.Lock()
	defer c.locker.Unlock()
	c.num++
	return c, c.num
}

func (c *Counter) Get() int64 {
	c.locker.Lock()
	defer c.locker.Unlock()
	return c.num
}

func (c *Counter) Reset() *Counter {
	c.locker.Lock()
	defer c.locker.Unlock()
	c.num = 0
	return c
}

func (c *Counter) Decr() (*Counter, int64) {
	c.locker.Lock()
	defer c.locker.Unlock()
	c.num--
	return c, c.num
}
