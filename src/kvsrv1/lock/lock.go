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
	lk.version = 0
	lk.ck.Put(lk.lockKey, released, lk.version)
	return lk
}

func (lk *Lock) Acquire() {
	// Your code here
	for {
		value, lockVersion, _ := lk.ck.Get(lk.lockKey)
		if value == released {
			err := lk.ck.Put(lk.lockKey, acquired, lockVersion)
			if err == rpc.ErrMaybe && value == acquired {
				return
			} else if err == rpc.OK {
				lk.mu.Lock()
				lk.version = lockVersion + 1
				lk.mu.Unlock()
				return
			}
		}
		time.Sleep(time.Millisecond * 10)
	}
}

func (lk *Lock) Release() {
	// Your code here
	lk.mu.Lock()
	unlockVersion := lk.version
	lk.mu.Unlock()
	for {
		value, version, _ := lk.ck.Get(lk.lockKey)
		if version == unlockVersion+1 && value == released {
			return
		}
		if version == unlockVersion {
			err := lk.ck.Put(lk.lockKey, released, version)
			if err == rpc.OK {
				lk.mu.Lock()
				lk.version = version + 1
				lk.mu.Unlock()
				return
			}
		}
		time.Sleep(time.Millisecond * 10)
	}
}
