package lock

import (
	"6.5840/kvsrv1/rpc"
	"6.5840/kvtest1"
	"sync"
	"time"
)

const (
	acquired = "Acquired"
	released = "Released"
)

type Lock struct {
	// IKVClerk is a go interface for k/v clerks: the interface hides
	// the specific Clerk type of ck but promises that ck supports
	// Put and Get.  The tester passes the clerk in when calling
	// MakeLock().
	ck kvtest.IKVClerk
	// You may add code here
	lockKey string
	version rpc.Tversion
	mu      sync.Mutex
}

// The tester calls MakeLock() and passes in a k/v clerk; your code can
// perform a Put or Get by calling lk.ck.Put() or lk.ck.Get().
//
// Use l as the key to store the "lock state" (you would have to decide
// precisely what the lock state is).
func MakeLock(ck kvtest.IKVClerk, l string) *Lock {
	lk := &Lock{ck: ck, lockKey: l}
	// You may add code here
	for {
		err := lk.ck.Put(lk.lockKey, released, 0)
		if err == rpc.OK || err == rpc.ErrVersion {
			return lk
		}
		time.Sleep(time.Millisecond * 10)
	}
}

func (lk *Lock) Acquire() {
	// Your code here
	for {
		value, lockVersion, err := lk.ck.Get(lk.lockKey)
		if err == rpc.OK && value == released {
			err = lk.ck.Put(lk.lockKey, acquired, lockVersion)
			if err == rpc.OK || err == rpc.ErrMaybe && value == acquired {
				return
			}
		}
		time.Sleep(time.Millisecond * 10)
	}
}

func (lk *Lock) Release() {
	// Your code here
	for {
		value, version, err := lk.ck.Get(lk.lockKey)
		if err == rpc.OK && value == acquired {
			err = lk.ck.Put(lk.lockKey, released, version)
			if err == rpc.OK || err == rpc.ErrMaybe && value == released {
				return
			}
		}
		time.Sleep(time.Millisecond * 10)
	}
}
